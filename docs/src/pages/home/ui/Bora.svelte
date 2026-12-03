<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { Cloud, docHref, Mascot, playOnView, reducedMotion, Sky } from '#shared/ui';

	import BoraChat from './BoraChat.svelte';
	import Columns from './Columns.svelte';
	import SectionHead from './SectionHead.svelte';

	const POINTS = [
		{
			title: 'Answers from the running system',
			text: 'Bora uses your projects, tasks, builds, activity, metrics and recent logs. Answers start with the conclusion.'
		},
		{
			title: 'Bora proposes, you decide',
			text: "Actions run only when you approve them, with your sign-in and your role's permissions."
		},
		{
			title: 'Private to you',
			text: 'Conversations are yours alone, including from administrators. Delete one or all at any time.'
		}
	];

	const SAYS = {
		idle: 'Ask me about any task',
		think: "Reading pay-91's logs…",
		happy: 'payments-db is stopped!'
	};

	let playing = $state(false);
	let mood = $state<keyof typeof SAYS>('idle');
	let look = $state<[number, number]>([0, 0]);
	let mascot = $state<HTMLElement>();

	const follow = (event: PointerEvent) => {
		if (event.pointerType !== 'mouse' || !mascot || reducedMotion()) return;
		const box = mascot.getBoundingClientRect();
		const dx = event.clientX - (box.left + box.width / 2);
		const dy = event.clientY - (box.top + box.height / 2);
		const length = Math.hypot(dx, dy) || 1;
		const reach = Math.min(1, length / 160);
		look = [(dx / length) * reach, (dy / length) * reach];
	};
</script>

<section class="pt-20">
	<div class="wrap">
		<SectionHead title="Ask Bora why it broke.">
			<p class="text-lead">
				Bora is Boreas's built-in assistant. It explains staging problems from your tasks, builds
				and recent logs, and reads code when Sourcebot is connected. You approve any change it
				proposes.
			</p>
			<a class="arrow-link mt-4" href={docHref('bora')}>
				What Bora can answer
				<ArrowRight size={16} />
			</a>
		</SectionHead>
		<div class="@container mt-10">
			<div
				class="stage @min-[36rem]:h-120"
				{@attach playOnView((on) => (playing = on))}
				onpointermove={follow}
				onpointerleave={() => (look = [0, 0])}
				role="img"
				aria-label="Someone asks Bora why pay-91 keeps failing. Bora reads the logs, finds the stopped database and proposes to start it. The action runs after it is approved."
			>
				<Sky soft time="noon" />
				<Cloud far class="top-62.5 left-10 w-60" />
				<div
					bind:this={mascot}
					class="absolute top-59 left-[calc(50%+17.5rem)] size-42 @max-[60rem]:hidden"
				>
					<Mascot {mood} {look} class="size-full" />
				</div>
				<span
					class="absolute top-46 right-[calc(50%-28rem)] rounded-card rounded-ee-chip bg-white px-3 py-2 text-footnote font-medium whitespace-nowrap text-label shadow-edge @max-[60rem]:hidden"
				>
					{SAYS[mood]}
				</span>
				<BoraChat
					{playing}
					onmood={(next) => (mood = next)}
					class="relative m-4 @min-[36rem]:absolute @min-[36rem]:top-8 @min-[36rem]:left-[calc(50%-17rem)] @min-[36rem]:m-0 @min-[36rem]:h-104 @min-[36rem]:w-136"
				/>
			</div>
		</div>
		<Columns class="mt-9" items={POINTS} />
	</div>
</section>
