<template>
	<BaseCard size="sm" class="grid gap-3">
		<template v-if="level">
			<div class="flex items-center gap-3">
				<span class="grid place-items-center w-10 h-10 shrink-0 rounded-md bg-[linear-gradient(135deg,var(--color-primary),var(--color-primary-container))] text-on-primary font-mono font-extrabold text-lg" aria-hidden="true">{{ level.level }}</span>
				<div class="flex-1 min-w-0 flex flex-col">
					<span class="font-extrabold text-[15px]">{{ t('level.label', { level: level.level }) }}</span>
					<span class="text-[12.5px] text-outline">{{ t('level.toNext', { n: formatNumber(level.xpForNext - level.xpIntoLevel), level: level.level + 1 }) }}</span>
				</div>
				<span class="text-[12.5px] text-outline font-mono font-bold whitespace-nowrap">{{ t('level.progress', { xp: formatNumber(level.xpIntoLevel), needed: formatNumber(level.xpForNext) }) }}</span>
			</div>
			<div
				class="h-2.5 rounded-pill bg-fill-muted overflow-hidden"
				role="progressbar"
				:aria-label="t('level.progressLabel', { level: level.level + 1 })"
				aria-valuemin="0"
				:aria-valuemax="level.xpForNext"
				:aria-valuenow="level.xpIntoLevel"
				:aria-valuetext="t('level.progress', { xp: level.xpIntoLevel, needed: level.xpForNext })"
			>
				<div class="h-full rounded-[inherit] bg-[linear-gradient(90deg,var(--color-primary),var(--color-primary-container))] transition-[width] duration-[400ms] ease-[ease] motion-reduce:transition-none" :style="{ width: `${percent}%` }"></div>
			</div>
		</template>
		<template v-else>
			<BaseSkeleton width="140px" height="1.2em" />
			<BaseSkeleton class="mt-1" width="100%" height="10px" shape="block" />
		</template>
	</BaseCard>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { LevelInfo } from '../../api/users';
import { t } from '../../i18n';
import { formatNumber } from '../../utils/format';
import BaseCard from '../base/BaseCard.vue';
import BaseSkeleton from '../base/BaseSkeleton.vue';

// level null: still loading.
const props = defineProps<{ level: LevelInfo | null | undefined }>();

const percent = computed(() => {
	const l = props.level;
	return l && l.xpForNext > 0 ? Math.min(100, (l.xpIntoLevel / l.xpForNext) * 100) : 0;
});
</script>
