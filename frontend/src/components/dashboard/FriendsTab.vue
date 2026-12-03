<template>
	<!-- minmax(0, ...) lets the column shrink below its content, so long text wraps instead of overflowing. -->
	<div class="grid grid-cols-[minmax(0,1fr)] gap-[22px]">
		<div class="flex flex-wrap justify-between items-end gap-5">
			<div>
				<h1 class="text-[26px] leading-[0.95] font-extrabold mt-0 mx-0 mb-1.5 tracking-[-0.02em]">{{ t('friends.title') }}</h1>
				<p class="m-0 text-outline text-[14.5px]">{{ t('friends.subtitle') }}</p>
			</div>
			<form class="flex gap-2.5 max-[720px]:w-full" @submit.prevent="addFriend">
				<BaseInput v-model="newUsername" name="friend-username" size="sm" class="min-w-[200px] max-[720px]:flex-1 max-[720px]:min-w-0" :error="addError" type="text" :placeholder="t('friends.addPlaceholder')" :aria-label="t('friends.addLabel')" :disabled="sending" />
				<BaseButton type="submit" :disabled="sending || !newUsername.trim()"><BaseIcon name="user-plus" :size="16" />{{ t('friends.add') }}</BaseButton>
			</form>
		</div>

		<BaseAlert v-if="addError">{{ addError }}</BaseAlert>
		<BaseAlert v-if="addNotice" variant="success">{{ addNotice }}</BaseAlert>
		<BaseAlert v-if="actionError">{{ actionError }}</BaseAlert>

		<BaseCard v-if="requests.length" tag="section">
			<h2 class="text-lg font-extrabold mt-0 mx-0 mb-4">{{ t('friends.pending') }}</h2>
			<div class="grid gap-2.5">
				<div v-for="request in requests" :key="request.id" class="flex items-center gap-3 px-3.5 py-3 rounded-[13px] bg-surface border border-border-subtle max-[480px]:flex-wrap">
					<BaseAvatar :name="request.requesterUsername" :src="apiAssetUrl(request.requesterAvatarUrl)" />
					<div class="flex-1 min-w-0">
						<RouterLink :to="{ name: 'user-profile', params: { username: request.requesterUsername } }" class="block text-inherit no-underline text-[13.5px] font-bold overflow-hidden text-ellipsis whitespace-nowrap hover:underline">{{ request.requesterUsername }}</RouterLink>
						<div class="text-[11.5px] text-outline">{{ t('friends.sent', { date: formatDate(request.createdAt) }) }}</div>
					</div>
					<div class="flex gap-2 max-[480px]:w-full max-[480px]:justify-end">
						<BaseButton size="sm" pill @click="respond(request.id, 'accept')">{{ t('friends.accept') }}</BaseButton>
						<BaseButton variant="outline" size="sm" pill @click="respond(request.id, 'decline')">{{ t('friends.ignore') }}</BaseButton>
					</div>
				</div>
			</div>
		</BaseCard>

		<BaseCard tag="section">
			<h2 class="text-lg font-extrabold mt-0 mx-0 mb-4">{{ t('friends.yours') }}</h2>
			<ListSkeleton v-if="status === 'loading'" :label="t('friends.loading')" avatar />
			<BaseAlert v-else-if="status === 'error'" @retry="loadFriendsAndRequests">
				{{ t('friends.loadError') }}
			</BaseAlert>
			<div v-else-if="friends.length" class="grid gap-2.5">
				<div v-for="friend in friends" :key="friend.friendId" class="flex items-center gap-3 px-3.5 py-3 rounded-[13px] bg-surface border border-border-subtle max-[480px]:flex-wrap">
					<BaseAvatar :name="friend.friendUsername" :src="apiAssetUrl(friend.avatarUrl)" :status="friend.online ? 'online' : 'offline'" />
					<div class="flex-1 min-w-0">
						<RouterLink :to="{ name: 'user-profile', params: { username: friend.friendUsername } }" class="block text-inherit no-underline text-[13.5px] font-bold overflow-hidden text-ellipsis whitespace-nowrap hover:underline">{{ friend.friendUsername }}</RouterLink>
						<div class="text-[11.5px] text-outline">
							<span :class="{ 'text-on-success-container font-bold': friend.online }">{{ formatLastSeen(friend.online, friend.lastSeenAt) }}</span>
							· {{ t('friends.since', { date: formatDate(friend.createdAt) }) }}
						</div>
					</div>
					<div class="flex gap-2 max-[480px]:w-full max-[480px]:justify-end">
						<template v-if="confirmingId === friend.friendId">
							<BaseButton variant="danger" size="sm" pill :disabled="removing" @click="remove(friend)">
								{{ t('friends.removeConfirm') }}
							</BaseButton>
							<BaseButton variant="outline" size="sm" pill :disabled="removing" @click="confirmingId = ''">
								{{ t('common.cancel') }}
							</BaseButton>
						</template>
						<template v-else>
							<BaseButton
								:to="{ name: 'chat', params: { username: friend.friendUsername } }"
								variant="outline"
								size="sm"
								pill
								:aria-label="t('friends.messageLabel', { name: friend.friendUsername })"
							>
								<BaseIcon name="message" :size="14" />{{ t('friends.message') }}
							</BaseButton>
							<BaseButton
								variant="ghost"
								size="sm"
								pill
								:aria-label="t('friends.removeLabel', { name: friend.friendUsername })"
								@click="confirmingId = friend.friendId"
							>
								{{ t('friends.remove') }}
							</BaseButton>
						</template>
					</div>
				</div>
			</div>
			<p v-else class="m-0 text-sm text-outline">{{ t('friends.none') }}</p>
		</BaseCard>
	</div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { apiAssetUrl } from '../../api/client';
import {
	fetchFriends,
	fetchFriendRequests,
	sendFriendRequest,
	acceptFriendRequest,
	declineFriendRequest,
	removeFriend,
	type Friend,
	type FriendRequest,
} from '../../api/friends';
import type { Profile } from '../../api/users';
import { PRESENCE_INTERVAL_MS } from '../../composables/useHeartbeat';
import { usePolling } from '../../composables/usePolling';
import { useLoader } from '../../composables/useLoader';
import { formatDate, formatLastSeen } from '../../utils/format';
import { sortByPresence } from '../../utils/friends';
import BaseAlert from '../base/BaseAlert.vue';
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseInput from '../base/BaseInput.vue';
import BaseButton from '../base/BaseButton.vue';
import BaseIcon from '../base/BaseIcon.vue';
import { t } from '../../i18n';
import ListSkeleton from './ListSkeleton.vue';

const props = defineProps<{ profile: Profile | null }>();

// Friends and requests load together: both lists are needed to check a new friend request.
const {
	data,
	status,
	load: loadFriendsAndRequests,
} = useLoader(
	async () => {
		const [friendList, requests] = await Promise.all([fetchFriends(), fetchFriendRequests()]);
		return { friends: sortByPresence(friendList), requests };
	},
	{ friends: [] as Friend[], requests: [] as FriendRequest[] },
);
const friends = computed(() => data.value.friends);
const requests = computed(() => data.value.requests);
const actionError = ref('');

const newUsername = ref('');
const sending = ref(false);
const addError = ref('');
const addNotice = ref('');

watch(newUsername, () => {
	addError.value = '';
});

// Catches requests the backend would reject anyway, so they never leave the browser.
function checkNewFriend(username: string): string {
	if (username === props.profile?.username) return t('friends.self');
	if (friends.value.some((f) => f.friendUsername === username)) return t('friends.already', { name: username });
	if (requests.value.some((r) => r.requesterUsername === username)) {
		return t('friends.incoming', { name: username });
	}
	return '';
}

async function addFriend() {
	const username = newUsername.value.trim();
	if (!username) return;

	addError.value = checkNewFriend(username);
	addNotice.value = '';
	if (addError.value) return;
	sending.value = true;
	try {
		await sendFriendRequest(username);
		addNotice.value = t('friends.requestSent', { name: username });
		newUsername.value = '';
	} catch (err) {
		addError.value = err instanceof Error ? err.message : t('friends.sendError');
	} finally {
		sending.value = false;
	}
}

const confirmingId = ref('');
const removing = ref(false);

async function remove(friend: Friend) {
	removing.value = true;
	addError.value = '';
	actionError.value = '';
	try {
		await removeFriend(friend.friendId);
		addNotice.value = t('friends.removed', { name: friend.friendUsername });
		confirmingId.value = '';
		await loadFriendsAndRequests();
	} catch (err) {
		actionError.value = err instanceof Error ? err.message : t('friends.removeError');
	} finally {
		removing.value = false;
	}
}

async function respond(id: string, action: 'accept' | 'decline') {
	actionError.value = '';
	try {
		if (action === 'accept') {
			await acceptFriendRequest(id);
		} else {
			await declineFriendRequest(id);
		}
		await loadFriendsAndRequests();
	} catch (err) {
		actionError.value = err instanceof Error ? err.message : t('friends.respondError');
	}
}

// Polling keeps the online status and new requests up to date.
usePolling(loadFriendsAndRequests, PRESENCE_INTERVAL_MS);
</script>
