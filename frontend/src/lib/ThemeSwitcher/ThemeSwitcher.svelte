<script lang="ts">
    import { onMount } from "svelte";
    import { themes } from "#lib/stores.ts";

    import Icon from "@iconify/svelte";
    import yaml from "js-yaml";

    let {
        settings,
        showHelp,
        onUpdateEditor
    }: {
        settings: any;
        showHelp?: boolean;
        onUpdateEditor?: (value: string) => void;
    } = $props();

    let darkMode = $state(false);

    onMount(() => {
        darkMode = window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
    });

    const setValue = (property: string, value: string) => {
        if (value) {
            document.documentElement.style.setProperty(`--${property}`, value);
        }
    };

    const applyTheme = (themeName: string) => {
        const themeData = $themes.find((theme) => theme.name === themeName);
        if (!themeData) return;

        setValue("color-background", themeData.backgroundColor);
        setValue("color-text-pri", themeData.primaryColor);
        setValue("color-text-acc", themeData.accentColor);
    };

    const selectTheme = (theme: string) => {
        if (darkMode) {
            settings.darkTheme = theme;
        } else {
            settings.lightTheme = theme;
        }

        applyTheme(theme);
        onUpdateEditor?.(yaml.dump(settings));
    };

    const toggleMode = () => {
        darkMode = !darkMode;
        const themeName = darkMode ? settings.darkTheme : settings.lightTheme;
        if (themeName) {
            applyTheme(themeName);
        }
    };
</script>
{#if showHelp}
    <span class="help">Setting theme for <b>{darkMode ? 'dark' : 'light'}</b> mode. Active mode will be chosen based on the browser's preference</span>
{/if}
<button
    class={darkMode ? "theme-mode dark" : "theme-mode"}
    type="button"
    aria-pressed={darkMode}
    onclick={toggleMode}
    ><Icon icon="mdi:theme-light-dark" inline /> {darkMode ? 'dark' : 'light'}</button
>
<div class="theme-selector">
    {#each $themes as theme}
        <button
            type="button"
            data-theme={theme.name}
            style="--color-background: {theme.backgroundColor}; --color-text-acc: {theme.accentColor}; --color-text-pri: {theme.primaryColor};"
            onclick={() => selectTheme(theme.name)}
            >{theme.name}</button
        >
    {/each}
</div>

<style>
    .theme-mode {
        font: var(--font);
        color: var(--color-text-acc);
        text-transform: uppercase;
        padding: 5px 5px;
        background-color: var(--color-background);
        border: 1px solid var(--color-text-acc) !important;
        transition: all 0.3s ease 0s;
        float: right;
        font-size: 1em;
        margin: 1em 0.125em 0 0;
    }

    .theme-mode:hover {
        background-color: var(--color-text-acc);
        color: var(--color-background);
        border: 1px solid var(--color-background) !important;
    }

    .theme-mode.dark {
        color: var(--color-background);
        background-color: var(--color-text-acc);
    }

    .theme-selector {
        border-bottom: 0px solid var(--color-text-acc);
        display: flex;
        flex-wrap: wrap;
    }

    .theme-selector button {
        font-family: var(--font);
        font-weight: 700;
        font-size: 0.8em;
        margin: 2px;
        width:128px;
        line-height: 3em;
        text-align: center;
        text-transform: uppercase;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis ellipsis;
        color: var(--color-text-pri);
        border: 1px solid var(--color-text-acc);
        background-color: var(--color-background);
        transition: all 0.3s ease 0s;
    }

    .theme-selector button:hover {
        background-color: var(--color-text-acc);
        color: var(--color-background);
        border: 1px solid var(--color-background) !important;
    }

    .help {
        color: var(--color-text-pri);
        font-size: 0.9em;
        display: inline-block;
        margin-left: 0.5em;
    }
</style>
