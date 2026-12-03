<script lang="ts">
	import KeyRound from '@lucide/svelte/icons/key-round';

	import { timeline } from '#shared/ui';

	import { PEOPLE } from '../model/people.ts';
	import Avatar from './Avatar.svelte';
	import Sheet from './Sheet.svelte';
	import SheetRow from './SheetRow.svelte';

	const MEMBERS = [
		{ person: PEOPLE.linh, role: 'Owner', tint: 'bg-accent-soft text-accent-text' },
		{ person: PEOPLE.thao, role: 'Member' },
		{ person: PEOPLE.minh, role: 'Operator' }
	];

	const NAME = 'font-medium text-label';

	let { play = 0 }: { play?: number } = $props();

	let invited = $state(false);

	$effect(() => {
		if (!play) return;
		return timeline(async (wait) => {
			invited = true;
			await wait(2600);
			invited = false;
		});
	});
</script>

<Sheet class="min-w-120">
	{#snippet head()}
		Members
		<span class="font-normal text-label-3">viewer · operator · member · owner</span>
	{/snippet}
	<div class="row-in" data-on={invited}>
		<div class="overflow-hidden bg-accent-soft/60">
			<SheetRow>
				<Avatar color={PEOPLE.an.color}>{PEOPLE.an.initial}</Avatar>
				<span class={NAME}>{PEOPLE.an.name}</span>
				<span class="text-label-3">invited just now</span>
				<span class="pill ms-auto">Viewer</span>
			</SheetRow>
		</div>
	</div>
	{#each MEMBERS as { person, role, tint } (person.name)}
		<SheetRow>
			<Avatar color={person.color}>{person.initial}</Avatar>
			<span class={NAME}>{person.name}</span>
			<span class={['pill ms-auto', tint]}>{role}</span>
		</SheetRow>
	{/each}
	<SheetRow>
		<Avatar color="var(--app-label-2)"><KeyRound size={14} /></Avatar>
		<span class={NAME}>staging-deployer</span>
		<span class="text-label-3">API token</span>
		<span class="pill ms-auto">Operator on web-523 only</span>
	</SheetRow>
</Sheet>
