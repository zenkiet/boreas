export const SITE = {
	name: 'Boreas',
	tagline: 'One test link for every task.',
	description:
		'Boreas runs your app in a Docker container for each task, with a stable link that developers and testers can share.',
	repo: 'https://github.com/zenkiet/boreas',
	webApp: 'https://app.boreas.zenkiet.dev/',
	play: 'https://play.google.com/store/apps/details?id=dev.zenkiet.boreas',
	appStore: 'https://apps.apple.com/vn/app/boreas-ai-devops-agent/id6840870733'
} as const;

export const GROUPS = [
	{ title: 'Start', files: ['README', 'getting-started', 'help'] },
	{ title: 'Use Boreas', files: ['tasks', 'projects-and-people', 'notifications', 'bora'] },
	{ title: 'Automate', files: ['deploy-from-ci', 'api'] },
	{ title: 'Operate', files: ['configuration', 'development'] },
	{ title: 'Legal', files: ['privacy', 'terms'] }
] as const;

export const INDEX = 'README';

export const slugOf = (file: string) => (file === INDEX ? '' : file);

// The team app and its store listings link to these three pages under /legal.
export const LEGAL: readonly string[] = ['help', 'privacy', 'terms'];

export const docPath = (slug: string) => {
	if (LEGAL.includes(slug)) return `/legal/${slug}`;
	return slug ? `/docs/${slug}` : '/docs';
};

export const markdownPath = (slug: string) => `${docPath(slug || 'index')}.md`;

export const apiPath = (slug: string) => docPath(slug ? `api-reference/${slug}` : 'api-reference');
