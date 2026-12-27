package services

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/hajimari/crdapps"
	"github.com/toboshii/hajimari/internal/hajimari/ingressapps"
	"github.com/toboshii/hajimari/internal/kube"
	crdappslists "github.com/toboshii/hajimari/internal/kube/lists/crdapps"
	"github.com/toboshii/hajimari/internal/kube/util"
	"github.com/toboshii/hajimari/internal/log"
	"github.com/toboshii/hajimari/internal/models"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/dynamic/dynamiclister"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	netlisters "k8s.io/client-go/listers/networking/v1"
	"k8s.io/client-go/tools/cache"
)

var (
	logger       = log.New()
	cacheMu      sync.RWMutex
	kubeAppCache []models.AppGroup
)

type AppService interface {
	GetCachedKubeApps() []models.AppGroup
}

type appService struct {
	logger *logrus.Logger
}

// NewAppService watches ingresses and Hajimari Application resources through
// informers and keeps a derived app cache up to date. Event handlers trigger a
// debounced rebuild; the resync period is only a safety net against missed
// events.
func NewAppService(logger *logrus.Logger) *appService {
	resyncSeconds := viper.GetInt("cacheResyncSeconds")
	if resyncSeconds <= 0 {
		resyncSeconds = 600
	}
	resync := time.Duration(resyncSeconds) * time.Second

	kubeClient := kube.GetClient()
	dynClient := kube.GetDynamicClient()

	factory := informers.NewSharedInformerFactory(kubeClient, resync)
	ingressInformer := factory.Networking().V1().Ingresses().Informer()

	dynFactory := dynamicinformer.NewFilteredDynamicSharedInformerFactory(dynClient, resync, metav1.NamespaceAll, nil)
	appInformer := dynFactory.ForResource(crdappslists.AppResource).Informer()

	ingressLister := factory.Networking().V1().Ingresses().Lister()
	appLister := dynamiclister.New(appInformer.GetIndexer(), crdappslists.AppResource)

	rebuild := func() {
		apps, err := buildKubeApps(kubeClient, ingressLister, appLister)
		if err != nil {
			logger.Errorf("Failed to rebuild kube app cache (keeping previous cache): %v", err)
			return
		}
		cacheMu.Lock()
		kubeAppCache = apps
		cacheMu.Unlock()
		total := 0
		for _, group := range apps {
			total += len(group.Apps)
		}
		logger.Debugf("Rebuilt kube app cache: %d groups, %d apps", len(apps), total)
	}

	trigger := newCacheRebuildTrigger(func() {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Errorf("Kube app cache rebuild panicked (keeping previous cache): %v", rec)
			}
		}()
		rebuild()
	})

	handler := cache.ResourceEventHandlerFuncs{
		AddFunc:    func(interface{}) { trigger.trigger() },
		UpdateFunc: func(interface{}, interface{}) { trigger.trigger() },
		DeleteFunc: func(interface{}) { trigger.trigger() },
	}
	if _, err := ingressInformer.AddEventHandler(handler); err != nil {
		logger.Errorf("Failed to register ingress informer handler: %v", err)
	}
	if _, err := appInformer.AddEventHandler(handler); err != nil {
		logger.Errorf("Failed to register application informer handler: %v", err)
	}

	stopCh := make(chan struct{})
	factory.Start(stopCh)
	dynFactory.Start(stopCh)

	logger.Infof("Watching ingresses and applications (resync every %ds)", resyncSeconds)

	// Wait briefly for the initial cache sync so first requests have apps. The
	// CRD informer may never sync if the CRD is not installed; don't block
	// startup forever in that case.
	synced := make(chan struct{})
	go func() {
		cache.WaitForCacheSync(stopCh, ingressInformer.HasSynced, appInformer.HasSynced)
		close(synced)
	}()
	select {
	case <-synced:
	case <-time.After(15 * time.Second):
		logger.Warn("Timed out waiting for informer caches to sync; serving what is available so far")
	}
	rebuild()

	return &appService{logger: logger}
}

func (as *appService) GetCachedKubeApps() []models.AppGroup {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	return kubeAppCache
}

func buildKubeApps(kubeClient kubernetes.Interface, ingressLister netlisters.IngressLister, appLister dynamiclister.Lister) ([]models.AppGroup, error) {
	appConfig, err := config.GetConfig()
	if err != nil {
		return nil, fmt.Errorf("reading configuration: %w", err)
	}

	namespaces, err := util.PopulateNamespaceList(kubeClient, appConfig.NamespaceSelector)
	if err != nil {
		return nil, fmt.Errorf("populating namespaces: %w", err)
	}

	var namespacesString string
	if len(namespaces) == 1 && namespaces[0] == metav1.NamespaceAll {
		namespacesString = "* (All Namespaces)"
	} else {
		namespacesString = strings.Join(namespaces, ", ")
	}
	logger.Debug("Looking for Hajimari objects in the following namespaces: ", namespacesString)

	allNamespaces := len(namespaces) == 1 && namespaces[0] == metav1.NamespaceAll
	allowedNamespaces := make(map[string]bool, len(namespaces))
	for _, namespace := range namespaces {
		allowedNamespaces[namespace] = true
	}
	namespaceAllowed := func(namespace string) bool {
		return allNamespaces || allowedNamespaces[namespace]
	}

	ingressObjects, err := ingressLister.List(labels.Everything())
	if err != nil {
		return nil, fmt.Errorf("listing ingresses: %w", err)
	}
	appObjects, err := appLister.List(labels.Everything())
	if err != nil {
		return nil, fmt.Errorf("listing applications: %w", err)
	}

	// Informer List order follows map iteration and is not stable across
	// rebuilds; sort so app group ordering doesn't shuffle on every change.
	sort.Slice(ingressObjects, func(i, j int) bool {
		if ingressObjects[i].Namespace != ingressObjects[j].Namespace {
			return ingressObjects[i].Namespace < ingressObjects[j].Namespace
		}
		return ingressObjects[i].Name < ingressObjects[j].Name
	})
	sort.Slice(appObjects, func(i, j int) bool {
		if appObjects[i].GetNamespace() != appObjects[j].GetNamespace() {
			return appObjects[i].GetNamespace() < appObjects[j].GetNamespace()
		}
		return appObjects[i].GetName() < appObjects[j].GetName()
	})

	ingresses := make([]networkingv1.Ingress, 0, len(ingressObjects))
	for _, ingress := range ingressObjects {
		if namespaceAllowed(ingress.Namespace) {
			ingresses = append(ingresses, *ingress)
		}
	}

	applications := make([]unstructured.Unstructured, 0, len(appObjects))
	for _, app := range appObjects {
		if namespaceAllowed(app.GetNamespace()) {
			applications = append(applications, *app)
		}
	}

	ingressApps := ingressapps.AppsFromIngresses(ingresses, *appConfig, *util.NewReplicaStatusGetter(kubeClient))
	crdApps := crdapps.AppsFromObjects(applications)

	return append(ingressApps, crdApps...), nil
}

// cacheRebuildTrigger coalesces bursts of informer events (e.g. the initial
// add storm or a resync) into a single rebuild.
type cacheRebuildTrigger struct {
	mu      sync.Mutex
	timer   *time.Timer
	rebuild func()
}

func newCacheRebuildTrigger(rebuild func()) *cacheRebuildTrigger {
	return &cacheRebuildTrigger{rebuild: rebuild}
}

func (t *cacheRebuildTrigger) trigger() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		return
	}
	t.timer = time.AfterFunc(500*time.Millisecond, func() {
		t.mu.Lock()
		t.timer = nil
		t.mu.Unlock()
		t.rebuild()
	})
}
