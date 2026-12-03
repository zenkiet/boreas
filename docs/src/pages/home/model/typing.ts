export type Token = [text: string, tone?: string];

export const lengthOf = (tokens: Token[]) => tokens.reduce((sum, [text]) => sum + text.length, 0);

export const cut = (tokens: Token[], count: number) => {
	const out: Token[] = [];
	for (const [text, tone] of tokens) {
		if (count <= 0) break;
		out.push([text.slice(0, count), tone]);
		count -= text.length;
	}
	return out;
};
