<template>
	<BaseCard tag="section">
		<div class="flex justify-between items-baseline gap-3 mb-4">
			<h2 class="m-0 text-lg font-extrabold">{{ t('achievements.title') }}</h2>
			<span v-if="status === 'ready'" class="font-mono text-xs font-bold text-outline">{{ t('achievements.unlockedCount', { n: unlockedCount, total: achievements.length }) }}</span>
		</div>
		<ListSkeleton v-if="status === 'loading'" :label="t('achievements.loading')" />
		<BaseAlert v-else-if="status === 'error'" @retry="emit('retry')">{{ t('achievements.loadError') }}</BaseAlert>
		<ul v-else class="list-none m-0 p-0 grid grid-cols-[repeat(auto-fill,minmax(220px,1fr))] gap-2.5">
			<li v-for="a in achievements" :key="a.id" class="flex gap-3 p-3 rounded-md border border-border-subtle bg-surface">
				<span
					class="grid place-items-center w-[38px] h-[38px] shrink-0 rounded-sm"
					:class="a.unlocked ? 'bg-[linear-gradient(135deg,var(--color-primary),var(--color-primary-container))] text-on-primary' : 'bg-fill-muted text-outline'"
					aria-hidden="true"
				><BaseIcon :name="ACHIEVEMENT_ICONS[a.id]" :size="20" /></span>
				<div class="flex-1 min-w-0">
					<h3 class="m-0 text-[13.5px] font-extrabold" :class="{ 'text-on-surface-variant': !a.unlocked }">{{ t(`achievements.items.${a.id}.title`) }}</h3>
					<p class="mt-0.5 mx-0 mb-1.5 text-[12px] text-outline">{{ t(`achievements.items.${a.id}.text`) }}</p>
					<p v-if="a.unlocked && a.unlockedAt" class="inline-flex items-center gap-1 m-0 text-2xs font-bold text-on-success-container">
						<BaseIcon name="check" :size="12" />{{ t('achievements.unlockedOn', { date: formatDate(a.unlockedAt) }) }}
					</p>
					<template v-else>
						<span class="sr-only">{{ t('achievements.locked') }}</span>
						<div v-if="a.target > 1" class="flex items-center gap-2">
							<div
								class="flex-1 h-1.5 rounded-pill bg-fill-muted overflow-hidden"
								role="progressbar"
								:aria-label="t(`achievements.items.${a.id}.title`)"
								aria-valuemin="0"
								:aria-valuemax="a.target"
								:aria-valuenow="a.progress"
							>
								<div class="h-full bg-primary" :style="{ width: `${(a.progress / a.target) * 100}%` }"></div>
							</div>
							<span class="inline-flex items-center gap-1 m-0 text-2xs font-bold text-outline">{{ t('achievements.progress', { n: a.progress, target: a.target }) }}</span>
						</div>
					</template>
				</div>
			</li>
		</ul>
	</BaseCard>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { Achievement } from '../../api/progress';
import type { LoadStatus } from '../../composables/useLoader';
import { ACHIEVEMENT_ICONS } from '../../constants/achievements';
import { t } from '../../i18n';
import { formatDate } from '../../utils/format';
import BaseAlert from '../base/BaseAlert.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseIcon from '../base/BaseIcon.vue';
import ListSkeleton from './ListSkeleton.vue';

const props = defineProps<{ achievements: Achievement[]; status: LoadStatus }>();
const emit = defineEmits<{ retry: [] }>();

const unlockedCount = computed(() => props.achievements.filter((a) => a.unlocked).length);
</script>
