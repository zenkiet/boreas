<script lang="ts">
	import type { Table } from '#shared/content';

	let { table, coded = false }: { table: Table; coded?: boolean } = $props();
</script>

<div class="prose">
	<div class="table-wrap">
		<table>
			<thead>
				<tr>
					{#each table.head as heading (heading)}<th scope="col">{heading}</th>{/each}
				</tr>
			</thead>
			<tbody>
				{#each table.rows as [first, ...rest] (first)}
					<tr>
						<td>
							{#if coded}<code>{first}</code>{:else}<strong>{first}</strong>{/if}
						</td>
						{#each rest as cell, at (at)}<td>{cell}</td>{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>
