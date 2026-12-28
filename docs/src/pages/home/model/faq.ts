export const FAQ = [
	{
		question: 'Does Boreas build my app?',
		answer:
			'No. Your pipeline builds and publishes a Docker image. Boreas pulls that image and runs it for the task. It does not watch branches or create an environment for each one.'
	},
	{
		question: 'Are task links private?',
		answer:
			'Not by default. Anyone who can reach the server can browse the directory and open unlocked links. Project roles protect management, not the links. Set a task password or restrict network access when a preview should not be public.',
		more: {
			text: 'Lock a task with a password',
			slug: 'tasks',
			hash: 'lock-a-task-with-a-password'
		}
	},
	{
		question: 'What does my app need?',
		answer: 'It must work when served under a path such as `/storefront/web-523/`.',
		more: {
			text: 'Make your app work under its App URL',
			slug: 'tasks',
			hash: 'make-your-app-work-under-its-app-url'
		}
	},
	{
		question: 'Can I run untrusted code in it?',
		answer:
			'No. Containers share a Docker network and a web origin. Boreas is a staging tool for trusted apps, not a sandbox. Run it on a machine reserved for staging.'
	},
	{
		question: 'What do I need to run it?',
		answer:
			'Docker Engine with the Compose plugin. Compose starts Boreas, PostgreSQL and the notification service.'
	},
	{
		question: 'What does it cost?',
		answer: 'Nothing. You host Boreas yourself.'
	}
];
