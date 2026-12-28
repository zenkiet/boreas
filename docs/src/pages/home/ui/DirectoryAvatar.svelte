<script lang="ts">
	let { name, color }: { name: string; color: string } = $props();
</script>

<span
	aria-hidden="true"
	class="grid size-6 flex-none place-items-center rounded-full text-[0.625rem]/none font-semibold text-white"
	style:background-color={color}
>
	{name[0].toUpperCase()}
</span>
