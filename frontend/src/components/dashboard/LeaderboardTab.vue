<template>
	<div class="grid grid-cols-[minmax(0,1fr)] gap-[22px]">
		<div class="flex flex-wrap justify-between items-end gap-5">
			<div>
				<h1 class="text-[26px] leading-[0.95] font-extrabold mt-0 mx-0 mb-1.5 tracking-[-0.02em]">{{ t('leaderboard.title') }}</h1>
				<p class="m-0 text-outline text-[14.5px]">{{ t('leaderboard.subtitle') }}</p>
			</div>
			<div class="flex gap-1 p-1 rounded-[13px] bg-fill-muted" role="group" :aria-label="t('leaderboard.scopeLabel')">
				<button
					v-for="option in SCOPES"
					:key="option"
					type="button"
					class="px-4 py-[7px] border-none rounded-sm font-[inherit] font-bold text-sm cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
					:class="scope === option ? 'bg-surface-raised text-primary shadow-md' : 'bg-transparent text-outline'"
					:aria-pressed="scope === option"
					@click="scope = option"
				>
					{{ t(`leaderboard.${option}`) }}
				</button>
			</div>
		</div>

		<BaseCard v-if="status === 'ready' && board.me && !meInList" size="sm" class="flex flex-wrap items-center gap-3">
			<span class="font-extrabold">{{ t('leaderboard.yourRank') }}</span>
			<span class="inline-flex items-center gap-1 font-mono font-extrabold">#{{ board.me.rank }}</span>
			<span class="text-sm text-outline">{{ t('level.label', { level: board.me.level.level }) }} · {{ t('common.xp', { xp: formatNumber(board.me.xp) }) }}</span>
		</BaseCard>

		<BaseCard tag="section">
			<ListSkeleton v-if="status === 'loading'" :label="t('leaderboard.loading')" avatar />
			<BaseAlert v-else-if="status === 'error'" @retry="load">{{ t('leaderboard.loadError') }}</BaseAlert>
			<p v-else-if="!board.entries.length" class="m-0 text-sm text-outline">{{ t('leaderboard.empty') }}</p>
			<table v-else class="w-full border-collapse">
				<caption class="sr-only">{{ t(`leaderboard.${scope}`) }}</caption>
				<thead>
					<tr>
						<th scope="col" :class="[TH_LEFT, RANK_COL]">{{ t('leaderboard.rank') }}</th>
						<th scope="col" :class="TH_LEFT">{{ t('leaderboard.player') }}</th>
						<th scope="col" :class="TH_NUM">{{ t('leaderboard.level') }}</th>
						<th scope="col" :class="TH_NUM">{{ t('leaderboard.xp') }}</th>
						<th scope="col" :class="[TH_NUM, 'max-[600px]:hidden']">{{ t('leaderboard.wins') }}</th>
						<th scope="col" :class="[TH_NUM, 'max-[600px]:hidden']">{{ t('leaderboard.rounds') }}</th>
						<th scope="col" :class="[TH_NUM, 'max-[860px]:hidden']">{{ t('leaderboard.achievements') }}</th>
					</tr>
				</thead>
				<tbody>
					<tr v-for="entry in board.entries" :key="entry.userId" :class="{ '[&>td]:bg-focus-ring': entry.isMe }">
						<td :class="[TD, RANK_COL]">
							<span class="inline-flex items-center gap-1 font-mono font-extrabold" :class="{ 'text-primary': entry.rank === 1 }">
								<BaseIcon v-if="entry.rank === 1" name="trophy" :size="14" />{{ entry.rank }}
							</span>
						</td>
						<!-- Small screens: the player column gives way and long names end in "...", so the table fits. -->
						<td :class="[TD, 'max-[600px]:w-full max-[600px]:max-w-0']">
							<div class="flex items-center gap-2.5 min-w-0">
								<BaseAvatar :name="entry.username" :src="apiAssetUrl(entry.avatarUrl)" />
								<RouterLink v-if="!entry.isMe" :to="{ name: 'user-profile', params: { username: entry.username } }" class="text-inherit no-underline font-bold overflow-hidden text-ellipsis whitespace-nowrap hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary">{{ entry.username }}</RouterLink>
								<RouterLink v-else :to="{ name: 'profile' }" class="text-inherit no-underline font-bold overflow-hidden text-ellipsis whitespace-nowrap hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary">{{ entry.username }}</RouterLink>
								<BaseBadge v-if="entry.isMe" variant="primary">{{ t('leaderboard.you') }}</BaseBadge>
							</div>
						</td>
						<td :class="TD_NUM"><span class="inline-block min-w-7 px-2 py-0.5 rounded-pill bg-fill-muted font-mono font-extrabold text-xs text-center">{{ entry.level.level }}</span></td>
						<td :class="[TD_NUM, 'font-mono font-bold']">{{ formatNumber(entry.xp) }}</td>
						<td :class="[TD_NUM, 'font-mono font-bold max-[600px]:hidden']">{{ formatNumber(entry.wins) }}</td>
						<td :class="[TD_NUM, 'font-mono font-bold max-[600px]:hidden']">{{ formatNumber(entry.rounds) }}</td>
						<td :class="[TD_NUM, 'font-mono font-bold max-[860px]:hidden']">{{ entry.achievements }}</td>
					</tr>
				</tbody>
			</table>
		</BaseCard>
	</div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { apiAssetUrl } from '../../api/client';
import { fetchLeaderboard, type Leaderboard, type LeaderboardScope } from '../../api/progress';
import { useLoader } from '../../composables/useLoader';
import { t } from '../../i18n';
import { formatNumber } from '../../utils/format';
import BaseAlert from '../base/BaseAlert.vue';
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseBadge from '../base/BaseBadge.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseIcon from '../base/BaseIcon.vue';
import ListSkeleton from './ListSkeleton.vue';

// Table cells: numbers right-aligned, small screens with tighter padding.
const TH_LEFT = 'pt-0 px-2.5 pb-2.5 font-mono text-2xs font-bold tracking-[0.08em] uppercase text-outline max-[600px]:px-1.5 text-left';
const TH_NUM = 'pt-0 px-2.5 pb-2.5 font-mono text-2xs font-bold tracking-[0.08em] uppercase text-outline max-[600px]:px-1.5 text-right whitespace-nowrap';
const TD = 'p-2.5 border-t border-border-subtle text-md max-[600px]:px-1.5';
const TD_NUM = 'p-2.5 border-t border-border-subtle text-md max-[600px]:px-1.5 text-right whitespace-nowrap';
const RANK_COL = 'w-16 max-[600px]:w-11';

const SCOPES: LeaderboardScope[] = ['global', 'friends'];
const scope = ref<LeaderboardScope>('global');

const { data: board, status, load } = useLoader<Leaderboard>(() => fetchLeaderboard(scope.value), { entries: [] });

const meInList = computed(() => board.value.entries.some((e) => e.isMe));

watch(
	scope,
	() => {
		status.value = 'loading';
		load();
	},
	{ immediate: true },
);
</script>
