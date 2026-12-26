import { closeBrackets, closeBracketsKeymap } from "@codemirror/autocomplete";
import {
	defaultKeymap,
	history,
	historyKeymap,
	indentWithTab,
} from "@codemirror/commands";
import { javascript } from "@codemirror/lang-javascript";
import { yaml } from "@codemirror/lang-yaml";
import {
	bracketMatching,
	codeFolding,
	defaultHighlightStyle,
	foldGutter,
	foldKeymap,
	indentOnInput,
	indentUnit,
	syntaxHighlighting,
} from "@codemirror/language";
import { lintGutter, lintKeymap } from "@codemirror/lint";
import { highlightSelectionMatches, searchKeymap } from "@codemirror/search";
import { Compartment, EditorState } from "@codemirror/state";
import { oneDark } from "@codemirror/theme-one-dark";
import {
	drawSelection,
	dropCursor,
	EditorView,
	highlightActiveLine,
	highlightActiveLineGutter,
	highlightSpecialChars,
	keymap,
	lineNumbers,
	rectangularSelection,
} from "@codemirror/view";

export interface CodeMirrorOptions {
	parent: HTMLElement;
	doc?: string;
	mode?: string;
	readonly?: boolean;
	tab?: boolean;
	lineNumbers?: boolean;
	theme?: string;
	onChange?: (value: string) => void;
}

export interface CodeMirrorInstance {
	view: EditorView;
	getValue: () => string;
	setValue: (value: string) => void;
	setMode: (mode: string) => void;
	focus: () => void;
	destroy: () => void;
}

function languageExtension(mode: string) {
	switch (mode) {
		case "yaml":
			return yaml();
		case "json":
			return javascript();
		case "js":
		case "javascript":
			return javascript();
		default:
			return [];
	}
}

export function createCodeMirror(
	options: CodeMirrorOptions
): CodeMirrorInstance {
	const {
		parent,
		readonly = false,
		tab = true,
		lineNumbers: showLineNumbers = true,
		theme = "dracula",
	} = options;
	let currentMode = options.mode || "yaml";
	let destroyed = false;
	let applying = false;
	const language = new Compartment();

	const extensions = [
		...(showLineNumbers
			? [lineNumbers(), highlightActiveLineGutter()]
			: []),
		highlightSpecialChars(),
		history(),
		drawSelection(),
		dropCursor(),
		EditorState.allowMultipleSelections.of(true),
		indentOnInput(),
		syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
		bracketMatching(),
		closeBrackets(),
		rectangularSelection(),
		highlightActiveLine(),
		highlightSelectionMatches(),
		EditorView.lineWrapping,
		codeFolding(),
		foldGutter(),
		lintGutter(),
		indentUnit.of("  "),
		keymap.of([
			...(tab
				? [indentWithTab]
				: [
						{ key: "Tab", run: () => true },
						{ key: "Shift-Tab", run: () => true },
				  ]),

			...closeBracketsKeymap,
			...defaultKeymap,
			...searchKeymap,
			...historyKeymap,
			...foldKeymap,
			...lintKeymap,
		]),
		EditorState.tabSize.of(2),
		EditorState.readOnly.of(readonly),
		language.of(languageExtension(currentMode)),
		theme === "dracula" ? oneDark : [],
		EditorView.updateListener.of((update) => {
			if (update.docChanged && !applying) {
				options.onChange?.(update.state.doc.toString());
			}
		}),
	];

	const view = new EditorView({
		state: EditorState.create({
			doc: options.doc ?? "",
			extensions,
		}),
		parent,
	});

	return {
		view,
		getValue: () => view.state.doc.toString(),
		setValue(value: string) {
			if (destroyed) return;
			applying = true;
			try {
				view.dispatch({
					changes: {
						from: 0,
						to: view.state.doc.length,
						insert: value,
					},
				});
			} finally {
				applying = false;
			}
		},
		setMode(mode: string) {
			if (destroyed || mode === currentMode) return;
			currentMode = mode;
			view.dispatch({
				effects: language.reconfigure(languageExtension(mode)),
			});
		},
		focus: () => view.focus(),
		destroy() {
			if (destroyed) return;
			destroyed = true;
			view.destroy();
		},
	};
}

export { EditorView };
