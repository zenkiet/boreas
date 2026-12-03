<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import { docHref } from '#shared/ui';

	import { GROUPS } from '../model/menu.ts';

	// Escape hides the panel until the pointer or focus leaves the menu (WCAG 1.4.13).
	const dismissible: Attachment<HTMLElement> = (menu) => {
		const reset = () => delete menu.dataset.dismissed;
		const offs = [
			on(window, 'keydown', ({ key }) => {
				if (key !== 'Escape' || !menu.matches(':hover, :focus-within')) return;
				menu.dataset.dismissed = '';
				if (menu.querySelector('.panel')?.contains(document.activeElement))
					menu.querySelector('a')?.focus();
			}),
			on(menu, 'pointerleave', reset),
			on(menu, 'focusout', ({ relatedTarget }) => {
				if (!(relatedTarget instanceof Node && menu.contains(relatedTarget))) reset();
			})
		];
		return () => offs.forEach((off) => off());
	};
</script>

<div class="menu group relative" {@attach dismissible}>
	<a class="nav-link" href={docHref('')}>
		Docs
		<ChevronDown
			size={16}
			class="group-[:focus-within:not([data-dismissed])]:rotate-180 group-[:hover:not([data-dismissed])]:rotate-180 motion-safe:transition-[rotate] motion-safe:duration-200 motion-safe:ease-hover"
		/>
	</a>
	<div
		class="panel absolute start-1/2 top-[calc(100%+0.5rem)] z-60 -ms-110 grid w-220 grid-cols-3 gap-4 rounded-stage bg-white p-4 shadow-over before:absolute before:inset-x-0 before:-top-2.5 before:h-2.5"
	>
		{#each GROUPS as { title, items } (title)}
			<div>
				<p class="px-3 pt-1.5 pb-1 text-caption font-semibold text-label-2">{title}</p>
				{#each items as { slug, icon: Icon, name, text } (slug)}
					<a
						class="flex items-center gap-3 rounded-card px-3 py-2 transition-colors duration-150 hover:bg-fill-2"
						href={docHref(slug)}
					>
						<span
							class="grid size-9 flex-none place-items-center rounded-ctl bg-fill-3 text-label-2"
						>
							<Icon size={20} />
						</span>
						<span>
							<span class="block text-subhead font-medium text-label">{name}</span>
							<span class="block text-caption text-label-2">{text}</span>
						</span>
					</a>
				{/each}
			</div>
		{/each}
	</div>
</div>

<style>
	.panel {
		transform-origin: top;
		visibility: hidden;
		opacity: 0;
		translate: 0 4px;
		scale: 0.985;
	}

	.menu:not([data-dismissed]):is(:hover, :focus-within) .panel {
		visibility: visible;
		opacity: 1;
		translate: 0 0;
		scale: 1;
	}

	@media (prefers-reduced-motion: no-preference) {
		.panel {
			transition:
				opacity 0.14s ease-out,
				translate 0.2s var(--ease-out),
				scale 0.2s var(--ease-out),
				visibility 0s 0.14s;
		}

		.menu:not([data-dismissed]):is(:hover, :focus-within) .panel {
			transition-delay: 0s;
		}
	}
</style>
