<script lang="ts">
	import Columns from './Columns.svelte';
	import LoopDiagram from './LoopDiagram.svelte';
	import SectionHead from './SectionHead.svelte';

	const STEPS = [
		{
			title: 'Create a project and a task',
			text: 'A project for your product and a task for a change, such as `web-523`.'
		},
		{
			title: 'Your pipeline builds the image',
			text: 'CI builds and publishes a Docker image: the packaged app.'
		},
		{
			title: 'The pipeline asks Boreas to deploy',
			text: 'It names the image by digest, a fingerprint of the exact build.'
		},
		{
			title: 'Testers open the link',
			text: 'Later deploys use the same link, so a bookmark keeps working.'
		}
	];
</script>

<section id="how" class="pt-20">
	<div class="wrap">
		<SectionHead title="Stop taking turns on staging.">
			<p class="text-lead">
				On a shared staging server, deploying one change can replace another team's work. Boreas
				keeps those environments separate, each with its own link, assignees and testing status.
			</p>
		</SectionHead>
		<LoopDiagram />
		<Columns class="mt-10" items={STEPS} />
	</div>
</section>
