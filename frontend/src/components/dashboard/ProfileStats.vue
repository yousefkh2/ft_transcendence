<template>
	<section class="grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-4" :aria-label="t('overview.stats')" :aria-busy="loading || xp === null">
		<BaseCard v-for="stat in stats" :key="stat.label" size="sm">
			<span class="font-mono text-[11.5px] font-bold tracking-[0.08em] uppercase text-outline">{{ stat.label }}</span>
			<template v-if="stat.value === null">
				<BaseSkeleton class="mt-2.5 mx-0 mb-2" width="70px" height="30px" shape="block" />
				<BaseSkeleton width="90px" height="0.75em" />
			</template>
			<template v-else>
				<div class="text-2xl font-extrabold mt-2 mx-0 mb-0.5 tracking-[-0.02em]">{{ stat.value }}</div>
				<p class="m-0 text-[12.5px] text-outline">{{ stat.sub }}</p>
			</template>
		</BaseCard>
	</section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import BaseCard from '../base/BaseCard.vue';
import BaseSkeleton from '../base/BaseSkeleton.vue';
import { t } from '../../i18n';
import { formatNumber, formatPercent } from '../../utils/format';

// xp null: still loading the profile. loading: the round stats are still loading.
const props = defineProps<{
	xp: number | null;
	rounds: number;
	wins: number;
	losses: number;
	roundsSub: string;
	loading?: boolean;
}>();

const stats = computed(() => {
	const decided = props.wins + props.losses;
	const round = <T,>(value: T) => (props.loading ? null : value);
	return [
		{ label: t('stats.totalXp'), value: props.xp === null ? null : formatNumber(props.xp), sub: t('stats.earned') },
		{ label: t('stats.roundsPlayed'), value: round(formatNumber(props.rounds)), sub: props.roundsSub },
		{ label: t('stats.wins'), value: round(formatNumber(props.wins)), sub: t('stats.losses', { n: props.losses }) },
		{
			label: t('stats.winRate'),
			value: round(decided ? formatPercent(props.wins / decided) : '-'),
			sub: decided ? t('stats.ofFinished', { n: decided }) : t('stats.noFinished'),
		},
	];
});
</script>
