import type { Support } from '#shared/content';

const { BOREAS_LIBREDESK_URL: url, BOREAS_LIBREDESK_INBOX: inbox } = process.env;

export const support: Support | undefined =
	url && inbox ? { baseURL: url.replace(/\/$/, ''), inboxID: inbox } : undefined;
