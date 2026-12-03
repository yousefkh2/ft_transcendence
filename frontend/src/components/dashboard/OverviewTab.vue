<template>
	<div class="grid gap-[22px]">
		<section class="relative overflow-hidden bg-[linear-gradient(135deg,var(--color-surface-inverse)_0%,#26295c_100%)] rounded-[24px] p-10 max-[720px]:px-[22px] max-[720px]:py-7">
			<div class="absolute -top-[45%] right-[8%] w-[40%] aspect-square rounded-pill bg-[radial-gradient(circle,rgba(96,99,238,0.45)_0%,transparent_70%)] pointer-events-none"></div>
			<div class="relative max-w-[460px]">
				<BaseEyebrow variant="chip">{{ t('overview.nextUp') }}</BaseEyebrow>
				<h1 class="text-on-primary text-[32px] leading-[0.95] font-extrabold mt-0 mx-0 mb-2.5 tracking-[-0.02em] max-[720px]:text-[26px]">{{ t('overview.heroTitle') }}</h1>
				<p class="text-[#c7c9e0] text-[15px] leading-[1.6] mt-0 mx-0 mb-6">{{ t('overview.heroText') }}</p>
				<BaseButton to="/play" variant="gradient" size="lg"><BaseIcon name="play" />{{ t('overview.playNow') }}</BaseButton>
			</div>
		</section>

		<section class="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-4" :aria-label="t('overview.stats')">
			<LevelProgress :level="profile?.level" />
			<BaseCard size="sm">
				<span class="font-mono text-[11.5px] font-bold tracking-[0.08em] uppercase text-outline">{{ t('overview.roundsPlayed') }}</span>
				<template v-if="matchesStatus === 'ready'">
					<div class="text-2xl font-extrabold mt-2 mx-0 mb-0.5 tracking-[-0.02em]">{{ matches.length }}</div>
					<p class="m-0 text-[12.5px] text-outline">{{ t('overview.thisWeek', { n: roundsThisWeek }) }}</p>
				</template>
				<template v-else-if="matchesStatus === 'error'">
					<div class="text-2xl font-extrabold mt-2 mx-0 mb-0.5 tracking-[-0.02em]">-</div>
					<p class="m-0 text-[12.5px] text-outline">{{ t('overview.notAvailable') }}</p>
				</template>
				<template v-else>
					<BaseSkeleton class="mt-2.5 mx-0 mb-2" shape="block" width="70px" height="30px" />
					<BaseSkeleton width="90px" height="0.75em" />
				</template>
			</BaseCard>
		</section>

		<section class="grid grid-cols-[minmax(300px,1.6fr)_minmax(260px,1fr)] gap-[22px] max-[720px]:grid-cols-1">
			<BaseCard>
				<div class="flex justify-between items-center mb-[18px]">
					<h2 class="text-lg font-extrabold m-0">{{ t('overview.recentRounds') }}</h2>
				</div>
				<ListSkeleton v-if="matchesStatus === 'loading'" :label="t('overview.loadingRounds')" />
				<BaseAlert v-else-if="matchesStatus === 'error'" @retry="loadMatches">
					{{ t('overview.roundsError') }}
				</BaseAlert>
				<RoundList v-else-if="recentRounds.length" :matches="recentRounds" />
				<p v-else class="m-0 text-sm text-outline">{{ t('overview.noRounds') }}</p>
			</BaseCard>

			<BaseCard>
				<div class="flex justify-between items-center mb-[18px]">
					<h2 class="text-lg font-extrabold m-0">{{ t('overview.friends') }}</h2>
					<RouterLink :to="{ name: 'friends' }" class="no-underline px-1.5 py-px bg-transparent border-none text-primary font-bold text-sm cursor-pointer font-[inherit]">{{ t('overview.seeAll') }}</RouterLink>
				</div>
				<ListSkeleton v-if="friendsStatus === 'loading'" :label="t('overview.loadingFriends')" avatar />
				<BaseAlert v-else-if="friendsStatus === 'error'" @retry="loadFriends">
					{{ t('overview.friendsError') }}
				</BaseAlert>
				<div v-else-if="friends.length" class="grid gap-2.5">
					<div v-for="friend in friendsPreview" :key="friend.friendId" class="flex items-center gap-3.5 px-[15px] py-[13px] rounded-[13px] bg-surface border border-border-subtle">
						<BaseAvatar :name="friend.friendUsername" :src="apiAssetUrl(friend.avatarUrl)" :status="friend.online ? 'online' : 'offline'" />
						<div class="flex-1 min-w-0">
							<RouterLink :to="{ name: 'user-profile', params: { username: friend.friendUsername } }" class="block text-inherit no-underline overflow-hidden text-ellipsis whitespace-nowrap text-[13.5px] font-bold hover:underline">{{ friend.friendUsername }}</RouterLink>
							<div class="text-[11.5px]" :class="friend.online ? 'text-on-success-container font-bold' : 'text-outline'">{{ formatLastSeen(friend.online, friend.lastSeenAt) }}</div>
						</div>
					</div>
				</div>
				<p v-else class="m-0 text-sm text-outline">{{ t('overview.noFriends') }}</p>
			</BaseCard>
		</section>
	</div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { apiAssetUrl } from '../../api/client';
import { fetchFriends, type Friend } from '../../api/friends';
import { fetchMatchHistory, type MatchHistoryEntry, type Profile } from '../../api/users';
import BaseAlert from '../base/BaseAlert.vue';
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseButton from '../base/BaseButton.vue';
import BaseEyebrow from '../base/BaseEyebrow.vue';
import BaseIcon from '../base/BaseIcon.vue';
import { t } from '../../i18n';
import BaseSkeleton from '../base/BaseSkeleton.vue';
import ListSkeleton from './ListSkeleton.vue';
import RoundList from './RoundList.vue';
import LevelProgress from './LevelProgress.vue';
import { countSince } from '../../utils/matches';
import { formatLastSeen } from '../../utils/format';
import { sortByPresence } from '../../utils/friends';
import { PRESENCE_INTERVAL_MS } from '../../composables/useHeartbeat';
import { usePolling } from '../../composables/usePolling';
import { useLoader } from '../../composables/useLoader';

defineProps<{ profile: Profile | null }>();

// Rounds and friends load independently, so one failing request does not hide the other card.
const { data: matches, status: matchesStatus, load: loadMatches } = useLoader(fetchMatchHistory, [] as MatchHistoryEntry[]);
const { data: friends, status: friendsStatus, load: loadFriends } = useLoader(fetchFriends, [] as Friend[]);

const roundsThisWeek = computed(() => countSince(matches.value, 7));

const recentRounds = computed(() => matches.value.slice(0, 4));

const friendsPreview = computed(() => sortByPresence(friends.value).slice(0, 3));

onMounted(loadMatches);
usePolling(loadFriends, PRESENCE_INTERVAL_MS);
</script>
