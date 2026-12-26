<script lang="ts">
    import { fade } from "svelte/transition";
    import AppGroup from "./AppGroup.svelte";

    let {
        apps,
        showGroups,
        defaultIcon = "mdi:application",
        showUrl = true,
        showInfo = true,
        showStatus = true,
        targetBlank = false
    }: {
        apps: any;
        showGroups: boolean;
        defaultIcon?: string;
        showUrl?: boolean;
        showInfo?: boolean;
        showStatus?: boolean;
        targetBlank?: boolean;
    } = $props();
</script>

<div class="apps">
    <h3>Applications</h3>
    {#if apps.length === 0}
        <p>No apps here...yet</p>
    {:else}
        <div class={showGroups ? "apps_loop grouped" : "apps_loop"}>
            {#each apps as group}
                {#if showGroups}
                    <div class="links_item" in:fade={{ duration: 300 }}>
                        <h4>{group.group}</h4>
                        <div class="apps_group">
                            <AppGroup
                                {group}
                                {showUrl}
                                {showInfo}
                                {showStatus}
                                {defaultIcon}
                                {targetBlank}
                            />
                        </div>
                    </div>
                {:else}
                    <AppGroup
                        {group}
                        {showUrl}
                        {showInfo}
                        {showStatus}
                        {defaultIcon}
                        {targetBlank}
                    />
                {/if}
            {/each}
        </div>
    {/if}
</div>

<style>
    .apps_loop {
        display: grid;
        grid-column-gap: 0px;
        grid-row-gap: 0px;
        grid-template-columns: 1fr 1fr 1fr 1fr;
        grid-template-rows: 64px;
        padding-bottom: var(--module-spacing);
    }

    .apps_loop.grouped {
        grid-template-columns: 1fr 1fr;
        grid-template-rows: auto;
    }

    .apps_group {
        display: grid;
        grid-template-columns: 1fr 1fr 1fr;
    }

    .links_item h4 {
        color: var(--color-text-acc);
    }

    @media screen and (max-width: 1260px) {
        .apps_loop {
            grid-template-columns: 1fr 1fr 1fr;
            width: 90vw;
        }

        .apps_group {
            grid-template-columns: 1fr 1fr;
        }
    }

    @media screen and (max-width: 667px) {
        .apps_loop {
            grid-column-gap: 0px;
            grid-row-gap: 0px;
            grid-template-columns: 1fr 1fr;
            width: 90vw;
        }

        .apps_group {
            grid-template-columns: 1fr;
        }
    }
</style>
