export type Syntax = 'sh' | 'js' | 'py' | 'go' | 'json' | 'text';

export interface Token {
	text: string;
	kind: '' | 'k' | 's' | 'v' | 'c' | 'n' | 'f';
}

const WORDS: Record<Syntax, RegExp> = {
	sh: /^$/,
	js: /^(import|from|const|let|await|async|if|throw|new|return|for|of)$/,
	py: /^(import|from|as|if|raise|return|for|in|None|True|False)$/,
	go: /^(package|import|func|var|if|return|defer|nil)$/,
	json: /^(true|false|null)$/,
	text: /^$/
};

const LEX =
	/("(?:[^"\\\n]|\\.)*"|'[^'\n]*'|`[^`]*`)|(\/\/[^\n]*)|(#[^\n]*)|(\b\d+(?:\.\d+)?\b)|([A-Za-z_$][\w$]*)|(-{1,2}[A-Za-z][\w-]*)/g;

const LIMIT = 20_000;

const kindOf = (match: RegExpExecArray, code: string, syntax: Syntax): Token['kind'] => {
	const [text, quoted, slashes, hash, number, word, flag] = match;
	const end = match.index + text.length;
	if (quoted) return /^\s*:/.test(code.slice(end, end + 4)) ? 'v' : 's';
	if (slashes) return syntax === 'js' || syntax === 'go' ? 'c' : '';
	if (hash) return syntax === 'py' ? 'c' : '';
	if (number) return 'n';
	if (flag) return syntax === 'sh' && /\s/.test(code[match.index - 1] ?? '') ? 'v' : '';
	if (WORDS[syntax].test(word)) return 'k';
	return (syntax === 'sh' && word === 'curl') || code[end] === '(' ? 'f' : '';
};

export const highlight = (code: string, syntax: Syntax): Token[] => {
	if (syntax === 'text' || code.length > LIMIT) return [{ text: code, kind: '' }];
	const tokens: Token[] = [];
	let last = 0;
	for (const match of code.matchAll(LEX)) {
		if (match.index > last) tokens.push({ text: code.slice(last, match.index), kind: '' });
		tokens.push({ text: match[0], kind: kindOf(match, code, syntax) });
		last = match.index + match[0].length;
	}
	if (last < code.length) tokens.push({ text: code.slice(last), kind: '' });
	return tokens;
};
