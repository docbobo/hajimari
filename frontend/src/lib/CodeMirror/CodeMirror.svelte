<script lang="ts">
	import { onDestroy, onMount } from "svelte";
	import type { CodeMirrorInstance } from "./codemirror";

	let {
		readonly = false,
		lineNumbers = true,
		tab = true,
		theme = "dracula"
	}: {
		readonly?: boolean;
		lineNumbers?: boolean;
		tab?: boolean;
		theme?: string;
	} = $props();

	let container: HTMLDivElement | null = $state(null);
	let code = $state("");
	let mode = $state("yaml");
	let editor: CodeMirrorInstance | null = null;
	let destroyed = false;

	export function get() {
		return editor?.getValue() ?? code;
	}

	export async function set(new_code: string, new_mode: string) {
		code = new_code;
		mode = new_mode;
		if (editor) {
			editor.setMode(new_mode);
			editor.setValue(new_code);
		}
	}

	export function update(new_code: string) {
		code = new_code;
		if (!editor) return;
		const { scrollTop, scrollLeft } = editor.view.scrollDOM;
		editor.setValue(new_code);
		editor.view.scrollDOM.scrollTop = scrollTop;
		editor.view.scrollDOM.scrollLeft = scrollLeft;
	}

	export function resize() {
		editor?.view.requestMeasure();
	}

	export function focus() {
		editor?.focus();
	}

	export function setCursor(pos: number) {
		if (!editor) return;
		const length = editor.view.state.doc.length;
		editor.view.dispatch({
			selection: { anchor: Math.max(0, Math.min(pos, length)) },
		});
	}

	onMount(async () => {
		const { createCodeMirror } = await import("./codemirror");
		if (destroyed || !container) return;
		editor = createCodeMirror({
			parent: container,
			doc: code || "",
			mode,
			readonly,
			tab,
			lineNumbers,
			theme,
			onChange: (value) => {
				code = value;
			},
		});
	});

	onDestroy(() => {
		destroyed = true;
		editor?.destroy();
	});
</script>

<div class="codemirror-container" bind:this={container}></div>

<style>
	.codemirror-container {
		position: relative;
		width: 100%;
		height: 100%;
		border: 1px solid var(--color-text-acc) !important;
		line-height: 1.5;
		overflow: hidden;
	}

	.codemirror-container :global(.cm-editor) {
		height: 100%;
		font: 400 var(--font-code) / 1.7 var(--font-mono);
		background: transparent;
		color: var(--color-text-pri);
	}

	.codemirror-container :global(.cm-editor.cm-focused) {
		outline: none;
	}

	.codemirror-container :global(.cm-editor .cm-scroller) {
		font-family: var(--font-mono);
		line-height: 1.7;
		scrollbar-width: thin;
	}

	.codemirror-container :global(.cm-gutters) {
		background: transparent;
		border: none;
	}

	.codemirror-container :global(.cm-content) {
		padding-right: 4px;
	}
</style>
