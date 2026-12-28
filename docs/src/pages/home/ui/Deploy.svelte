<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { apiHref } from '#entities/api';
	import { docHref } from '#shared/ui';

	import DeployCard from './DeployCard.svelte';
</script>

<section id="features" class="wrap mt-9 nav:mt-16">
	<div
		class="grid items-center gap-6 border-y border-line py-9 nav:grid-cols-2 nav:gap-15 nav:py-12"
	>
		<div>
			<h2 class="display text-3xl sm:text-title2">Deploy from your pipeline</h2>
			<p class="mt-3 max-w-140 text-body/6.5 text-prose">
				One API call updates a running task. Send the same digest twice and Boreas leaves the
				container alone. Your team decides when a build is ready to test.
			</p>
			<div class="mt-1 flex flex-wrap gap-x-6 text-callout sm:mt-4 sm:gap-y-2">
				<a class="arrow-link" href={docHref('deploy-from-ci')}>CI guide <ArrowRight size={16} /></a>
				<a class="arrow-link" href={apiHref('post-projects-project-tasks-name-deploy')}>
					Deploy endpoint <ArrowRight size={16} />
				</a>
			</div>
			<details class="disclosure text-subhead/5.5 text-label-2 sm:mt-4">
				<summary
					class="min-h-11 w-fit cursor-pointer py-2.5 font-medium hover:text-label sm:min-h-0 sm:py-2"
				>
					Integrations
				</summary>
				<ul class="grid gap-2">
					<li>Run Boreas with Docker and PostgreSQL. Deploy with GitHub Actions or your own CI.</li>
					<li>
						Route alerts to Slack or ntfy with Apprise. The team app uses Firebase Cloud Messaging
						for push.
					</li>
					<li>Connect Sourcebot to search code and S3 to store files.</li>
				</ul>
			</details>
		</div>
		<DeployCard />
	</div>
</section>
