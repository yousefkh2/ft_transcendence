<template>
	<!-- Phones: one column. The list shows until a friend is picked, then only the conversation with a back arrow. -->
	<div class="grid grid-cols-[minmax(220px,300px)_minmax(0,1fr)] gap-[18px] h-[calc(100vh-220px)] min-h-[420px] max-[720px]:grid-cols-[minmax(0,1fr)] max-[720px]:h-[calc(100vh-230px)]">
		<BaseCard
			tag="section"
			size="sm"
			class="flex flex-col min-h-0"
			:class="{ 'max-[720px]:hidden': !!username }"
			:aria-label="t('chat.conversations')"
		>
			<h1 class="text-lg font-extrabold mt-0 mx-0 mb-3">{{ t('chat.title') }}</h1>
			<ListSkeleton v-if="status === 'loading'" :label="t('chat.loadingFriends')" avatar />
			<BaseAlert v-else-if="status === 'error'" @retry="loadFriends">{{ t('chat.friendsError') }}</BaseAlert>
			<ul v-else-if="friends.length" class="list-none m-0 p-0 grid gap-1.5 overflow-y-auto">
				<li v-for="friend in friends" :key="friend.friendId">
					<RouterLink
						:to="{ name: 'chat', params: { username: friend.friendUsername } }"
						class="flex items-center gap-2.5 py-[9px] px-2.5 rounded-md text-inherit no-underline border focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
						:class="friend.friendId === selected?.friendId ? 'bg-surface border-border-strong' : 'border-transparent hover:bg-fill-muted'"
						:aria-current="friend.friendId === selected?.friendId ? 'page' : undefined"
					>
						<BaseAvatar :name="friend.friendUsername" :src="apiAssetUrl(friend.avatarUrl)" :status="friend.online ? 'online' : 'offline'" />
						<span class="flex-1 min-w-0 flex flex-col">
							<span class="text-[13.5px] font-bold overflow-hidden text-ellipsis whitespace-nowrap">{{ friend.friendUsername }}</span>
							<span class="text-[11.5px]" :class="friend.online ? 'text-on-success-container font-bold' : 'text-outline'">{{ formatLastSeen(friend.online, friend.lastSeenAt) }}</span>
						</span>
						<span v-if="unreadFor(friend.friendId)" class="min-w-5 px-1.5 py-0.5 rounded-pill bg-primary text-on-primary font-mono text-2xs font-bold text-center" :aria-label="t('chat.unread', { n: unreadFor(friend.friendId) })">
							{{ unreadFor(friend.friendId) }}
						</span>
					</RouterLink>
				</li>
			</ul>
			<div v-else class="m-0 text-sm text-outline [&_p]:mt-0 [&_p]:mx-0 [&_p]:mb-3">
				<p>{{ t('chat.noFriends') }}</p>
				<BaseButton :to="{ name: 'friends' }" size="sm" pill><BaseIcon name="user-plus" :size="16" />{{ t('chat.findFriends') }}</BaseButton>
			</div>
		</BaseCard>

		<BaseCard tag="section" size="sm" class="flex flex-col min-h-0" :class="{ 'max-[720px]:hidden': !username }">
			<template v-if="selected">
				<header class="flex items-center gap-3 pb-3 border-b border-border-subtle">
					<RouterLink :to="{ name: 'chat' }" class="hidden text-outline rounded-sm max-[720px]:flex focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary" :aria-label="t('chat.back')">
						<BaseIcon name="arrow-left" :size="18" />
					</RouterLink>
					<BaseAvatar :name="selected.friendUsername" :src="apiAssetUrl(selected.avatarUrl)" :status="selected.online ? 'online' : 'offline'" size="md" />
					<div class="flex-1 min-w-0 flex flex-col">
						<h2 class="m-0 text-[15px] font-extrabold overflow-hidden text-ellipsis whitespace-nowrap">{{ selected.friendUsername }}</h2>
						<span class="text-[11.5px]" :class="selected.online ? 'text-on-success-container font-bold' : 'text-outline'">{{ formatLastSeen(selected.online, selected.lastSeenAt) }}</span>
					</div>
					<BaseButton :to="{ name: 'user-profile', params: { username: selected.friendUsername } }" variant="ghost" size="sm" pill>
						{{ t('chat.viewProfile') }}
					</BaseButton>
				</header>

				<p v-if="!connected" class="mt-2 mx-0 mb-0 text-xs text-outline" role="status">{{ t('chat.reconnecting') }}</p>

				<div ref="scroller" class="flex-1 min-h-0 overflow-y-auto flex flex-col gap-1.5 py-3.5 px-0.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary" role="log" :aria-label="t('chat.historyLabel', { name: selected.friendUsername })" tabindex="0">
					<ListSkeleton v-if="messagesStatus === 'loading'" :label="t('chat.loading')" />
					<BaseAlert v-else-if="messagesStatus === 'error'" @retry="openConversation">{{ t('chat.loadError') }}</BaseAlert>
					<template v-else>
						<div v-if="hasMore" class="flex justify-center mb-2">
							<BaseButton variant="outline" size="sm" pill :disabled="loadingOlder" @click="loadOlder">{{ t('chat.loadOlder') }}</BaseButton>
						</div>
						<p v-if="!messages.length" class="m-auto text-center text-sm text-outline">{{ t('chat.empty', { name: selected.friendUsername }) }}</p>
						<div v-for="message in messages" :key="message.id" class="flex" :class="{ 'justify-end': message.senderId === myId }">
							<div
								class="max-w-[min(75%,520px)] py-2 px-3 border"
								:class="message.senderId === myId ? 'rounded-[16px_16px_4px_16px] bg-primary border-primary text-on-primary' : 'rounded-[16px_16px_16px_4px] bg-surface border-border-subtle'"
							>
								<span class="sr-only">{{ message.senderId === myId ? t('chat.you') : selected.friendUsername }}:</span>
								<p class="m-0 text-md leading-[1.4] whitespace-pre-wrap wrap-anywhere">{{ message.body }}</p>
								<time
									class="block mt-0.5 text-2xs text-right"
									:class="message.senderId === myId ? 'text-[rgba(255,255,255,0.85)]' : 'text-outline'"
									:datetime="message.createdAt"
								>{{ formatMessageTime(message.createdAt) }}</time>
							</div>
						</div>
					</template>
				</div>

				<form class="flex items-end gap-2.5 pt-3 border-t border-border-subtle" @submit.prevent="send">
					<label :for="inputId" class="sr-only">{{ t('chat.inputLabel', { name: selected.friendUsername }) }}</label>
					<textarea
						:id="inputId"
						ref="input"
						v-model="draft"
						class="flex-1 min-h-[42px] max-h-[140px] resize-y py-2.5 px-3.5 rounded-md border bg-surface-raised text-on-surface font-[inherit] leading-[inherit] text-md focus:outline-none focus:border-primary focus:shadow-[0_0_0_3px_var(--color-focus-ring)]"
						:class="sendError ? 'border-error' : 'border-border-strong'"
						rows="1"
						:maxlength="CHAT_MESSAGE_MAX"
						:placeholder="t('chat.placeholder', { name: selected.friendUsername })"
						:aria-invalid="sendError ? 'true' : undefined"
						:aria-describedby="sendError ? errorId : counterId"
						@keydown.enter.exact.prevent="send"
					></textarea>
					<BaseButton type="submit" :disabled="sending || !draft.trim()" :aria-label="t('chat.send')">
						<BaseIcon name="send" :size="16" /><span class="max-[720px]:sr-only">{{ t('chat.send') }}</span>
					</BaseButton>
				</form>
				<p v-if="sendError" :id="errorId" class="mt-1.5 mx-0 mb-0 text-2xs text-error" role="alert">{{ sendError }}</p>
				<p v-else :id="counterId" class="mt-1.5 mx-0 mb-0 text-2xs" :class="draftLength > CHAT_MESSAGE_MAX - 100 ? 'text-error' : 'text-outline'">
					{{ t('chat.counter', { n: draftLength, max: CHAT_MESSAGE_MAX }) }}
				</p>
			</template>

			<BaseAlert v-else-if="username && status === 'ready'">{{ t('chat.notFriend', { name: username }) }}</BaseAlert>
			<div v-else class="flex-1 flex flex-col items-center justify-center gap-2 text-outline text-sm">
				<BaseIcon name="message" :size="32" />
				<p>{{ t('chat.pickFriend') }}</p>
			</div>
		</BaseCard>
	</div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue';
import { useRoute } from 'vue-router';
import { apiAssetUrl } from '../../api/client';
import { CHAT_MESSAGE_MAX, fetchChatMessages, fetchUnreadCounts, markChatRead, sendChatMessage, type ChatMessage } from '../../api/chat';
import { fetchFriends, type Friend } from '../../api/friends';
import type { Profile } from '../../api/users';
import { useChatSocket } from '../../composables/useChatSocket';
import { PRESENCE_INTERVAL_MS } from '../../composables/useHeartbeat';
import { useLoader, type LoadStatus } from '../../composables/useLoader';
import { usePolling } from '../../composables/usePolling';
import { locale, t } from '../../i18n';
import { formatLastSeen } from '../../utils/format';
import { sortByPresence } from '../../utils/friends';
import BaseAlert from '../base/BaseAlert.vue';
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseButton from '../base/BaseButton.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseIcon from '../base/BaseIcon.vue';
import ListSkeleton from './ListSkeleton.vue';

const PAGE_SIZE = 50;

const props = defineProps<{ profile: Profile | null }>();
const myId = computed(() => props.profile?.id ?? '');

const route = useRoute();
const username = computed(() => (typeof route.params.username === 'string' ? route.params.username : ''));

// Friends and unread counters, polled like the friends tab so the online status stays fresh.
const unread = ref<Record<string, number>>({});
const {
	data: friendsData,
	status,
	load: loadFriends,
} = useLoader(async () => {
	const [list, counts] = await Promise.all([fetchFriends(), fetchUnreadCounts()]);
	unread.value = counts;
	return sortByPresence(list);
}, [] as Friend[]);
const friends = computed(() => friendsData.value);
usePolling(loadFriends, PRESENCE_INTERVAL_MS);

const selected = computed(() => friends.value.find((f) => f.friendUsername === username.value) ?? null);

// The open conversation counts as read, even if a poll returns before the read was saved.
function unreadFor(friendId: string) {
	return friendId === selected.value?.friendId ? 0 : (unread.value[friendId] ?? 0);
}

// Messages of the open conversation.
const messages = ref<ChatMessage[]>([]);
const messagesStatus = ref<LoadStatus>('loading');
const hasMore = ref(false);
const loadingOlder = ref(false);
const scroller = ref<HTMLElement | null>(null);
const input = ref<HTMLTextAreaElement | null>(null);
// The message being written; cleared when another conversation is opened.
const draft = ref('');
const sendError = ref('');

function addMessage(message: ChatMessage) {
	if (messages.value.some((m) => m.id === message.id)) return;
	messages.value = [...messages.value, message];
}

function isNearBottom() {
	const el = scroller.value;
	return !el || el.scrollHeight - el.scrollTop - el.clientHeight < 80;
}

async function scrollToBottom() {
	await nextTick();
	if (scroller.value) scroller.value.scrollTop = scroller.value.scrollHeight;
}

function markRead(friendId: string) {
	markChatRead(friendId).catch(() => {});
	unread.value = { ...unread.value, [friendId]: 0 };
}

async function openConversation() {
	const friend = selected.value;
	if (!friend) return;
	messagesStatus.value = 'loading';
	try {
		const page = await fetchChatMessages(friend.friendId);
		// The user may have switched to another friend while this was loading.
		if (selected.value?.friendId !== friend.friendId) return;
		messages.value = page;
		hasMore.value = page.length === PAGE_SIZE;
		messagesStatus.value = 'ready';
		markRead(friend.friendId);
		await scrollToBottom();
	} catch {
		if (selected.value?.friendId === friend.friendId) messagesStatus.value = 'error';
	}
}

async function loadOlder() {
	const friend = selected.value;
	const oldest = messages.value[0];
	if (!friend || !oldest) return;
	loadingOlder.value = true;
	const el = scroller.value;
	const distanceFromBottom = el ? el.scrollHeight - el.scrollTop : 0;
	try {
		const page = await fetchChatMessages(friend.friendId, oldest.createdAt);
		if (selected.value?.friendId !== friend.friendId) return;
		messages.value = [...page, ...messages.value];
		hasMore.value = page.length === PAGE_SIZE;
		// Keep the messages the user was reading in the same place.
		await nextTick();
		if (el) el.scrollTop = el.scrollHeight - distanceFromBottom;
	} catch {
		sendError.value = t('chat.loadError');
	} finally {
		loadingOlder.value = false;
	}
}

watch(
	() => selected.value?.friendId,
	(id, previous) => {
		if (id === previous) return;
		messages.value = [];
		draft.value = '';
		sendError.value = '';
		if (id) openConversation();
	},
	{ immediate: true },
);

// Live messages: add them to the open conversation, or count them as unread for the other friends.
const { connected } = useChatSocket(
	(message) => {
		const friend = selected.value;
		const partner = message.senderId === myId.value ? message.recipientId : message.senderId;
		if (friend && partner === friend.friendId) {
			const stick = message.senderId === myId.value || isNearBottom();
			addMessage(message);
			if (message.senderId !== myId.value) markRead(friend.friendId);
			if (stick) scrollToBottom();
		} else if (message.recipientId === myId.value) {
			unread.value = { ...unread.value, [message.senderId]: (unread.value[message.senderId] ?? 0) + 1 };
		}
	},
	// After a reconnect, reload what may have arrived while the connection was down.
	() => {
		loadFriends();
		if (selected.value) openConversation();
	},
);

// Writing a message.
const inputId = useId();
const errorId = useId();
const counterId = useId();
const sending = ref(false);
const draftLength = computed(() => [...draft.value].length);

watch(draft, () => {
	sendError.value = '';
});

function validateDraft(text: string): string {
	if (!text) return t('chat.emptyMessage');
	if ([...text].length > CHAT_MESSAGE_MAX) return t('chat.tooLong', { max: CHAT_MESSAGE_MAX });
	return '';
}

async function send() {
	const friend = selected.value;
	const text = draft.value.trim();
	if (!friend || sending.value) return;
	sendError.value = validateDraft(text);
	if (sendError.value) return;

	sending.value = true;
	try {
		const message = await sendChatMessage(friend.friendId, text);
		addMessage(message);
		draft.value = '';
		scrollToBottom();
	} catch (err) {
		sendError.value = err instanceof Error ? err.message : t('chat.sendError');
	} finally {
		sending.value = false;
		input.value?.focus();
	}
}

// "14:05" for today, otherwise also the date.
function formatMessageTime(iso: string) {
	const date = new Date(iso);
	const sameDay = date.toDateString() === new Date().toDateString();
	return date.toLocaleString(locale.value, sameDay ? { hour: '2-digit', minute: '2-digit' } : { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
}
</script>
