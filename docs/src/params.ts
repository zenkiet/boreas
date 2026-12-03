import { defineParams } from '@sveltejs/kit/params';

export const params = defineParams({
	markdown: (param) => (param.endsWith('.md') ? param : undefined)
});
