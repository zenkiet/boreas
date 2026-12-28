import Bell from '@lucide/svelte/icons/bell';
import Book from '@lucide/svelte/icons/book';
import Box from '@lucide/svelte/icons/box';
import CodeXml from '@lucide/svelte/icons/code-xml';
import GitBranch from '@lucide/svelte/icons/git-branch';
import Settings2 from '@lucide/svelte/icons/settings-2';
import Smartphone from '@lucide/svelte/icons/smartphone';
import Sparkle from '@lucide/svelte/icons/sparkle';
import Users from '@lucide/svelte/icons/users';
import Zap from '@lucide/svelte/icons/zap';

export const GROUPS = [
	{
		title: 'Start',
		items: [
			{ slug: '', icon: Book, name: 'Introduction', text: 'What Boreas is and what it is not' },
			{
				slug: 'getting-started',
				icon: Zap,
				name: 'Get started',
				text: 'Install, sign in and run a first task'
			},
			{
				slug: 'help',
				icon: Smartphone,
				name: 'Team app',
				text: 'Get the app, connect and sign in'
			}
		]
	},
	{
		title: 'Use Boreas',
		items: [
			{
				slug: 'tasks',
				icon: Box,
				name: 'Work with tasks',
				text: 'Statuses, settings, folders and locks'
			},
			{
				slug: 'projects-and-people',
				icon: Users,
				name: 'Projects and people',
				text: 'Accounts, roles, grants and assignees'
			},
			{
				slug: 'notifications',
				icon: Bell,
				name: 'Notifications',
				text: 'The feed, Slack or ntfy, and push'
			},
			{
				slug: 'bora',
				icon: Sparkle,
				name: 'Bora',
				text: 'What the assistant can answer and change'
			}
		]
	},
	{
		title: 'Automate and operate',
		items: [
			{
				slug: 'deploy-from-ci',
				icon: GitBranch,
				name: 'Deploy from your pipeline',
				text: 'Tokens, deploys by digest, build progress'
			},
			{
				slug: 'api',
				icon: CodeXml,
				name: 'API guide',
				text: 'Authentication, live streams, the reference'
			},
			{
				slug: 'configuration',
				icon: Settings2,
				name: 'Configuration',
				text: 'Install, upgrade, back up, settings, HTTPS'
			}
		]
	}
];
