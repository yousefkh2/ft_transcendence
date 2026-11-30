<template>
	<div class="grid gap-2.5" role="status">
		<span class="sr-only">{{ label }}</span>
		<div v-for="n in rows" :key="n" class="flex items-center gap-3 px-3.5 py-3 rounded-[13px] border border-border-subtle">
			<BaseSkeleton :shape="avatar ? 'circle' : 'block'" width="34px" height="34px" />
			<div class="flex-1 grid gap-[7px]">
				<BaseSkeleton :width="n % 2 ? '45%' : '60%'" />
				<BaseSkeleton width="30%" height="0.65em" />
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import BaseSkeleton from '../base/BaseSkeleton.vue';

// Placeholder rows in the shape of the friend and round lists while they load.
withDefaults(defineProps<{ label: string; rows?: number; avatar?: boolean }>(), { rows: 3, avatar: false });
</script>
