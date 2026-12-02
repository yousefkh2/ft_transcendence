<template>
	<div class="flex flex-col min-h-screen bg-surface text-on-surface font-display">
		<header class="sticky top-0 z-40 flex items-center justify-between gap-6 px-8 py-3.5 bg-[rgba(249,249,255,0.85)] backdrop-blur-md border-b border-border max-[720px]:flex-wrap max-[720px]:gap-3 max-[720px]:px-4 max-[720px]:py-3">
			<div class="flex items-center gap-2.5">
				<img src="../../images/logo-transparent.png" alt="LingoDash" class="w-[34px] h-[34px] object-contain" />
				<!-- Small phones: logo without name, logout as icon only, so the header fits on one line in every language. -->
				<span class="font-extrabold text-lg tracking-[-0.01em] max-[480px]:hidden">LingoDash</span>
			</div>

			<nav class="flex gap-1.5 max-w-full overflow-x-auto [scrollbar-width:none] bg-[rgba(118,117,134,0.09)] rounded-[13px] p-1 max-[720px]:order-3 max-[720px]:w-full" :aria-label="t('dashboard.tabs')">
				<RouterLink :to="{ name: 'dashboard' }" :class="TAB" exact-active-class="active">{{ t('titles.overview') }}</RouterLink>
				<RouterLink :to="{ name: 'friends' }" :class="TAB" exact-active-class="active">{{ t('titles.friends') }}</RouterLink>
				<RouterLink :to="{ name: 'chat' }" :class="TAB" active-class="active">{{ t('titles.chat') }}</RouterLink>
				<RouterLink :to="{ name: 'leaderboard' }" :class="TAB" exact-active-class="active">{{ t('titles.leaderboard') }}</RouterLink>
				<RouterLink :to="{ name: 'profile' }" :class="TAB" exact-active-class="active">{{ t('dashboard.profileTab') }}</RouterLink>
			</nav>

			<div class="flex items-center gap-3.5 max-[720px]:gap-2.5 max-[480px]:gap-1.5">
				<LanguageSwitcher />
				<div class="flex items-center gap-[7px] px-[13px] py-[7px] rounded-pill bg-surface-raised border border-border-strong">
					<span class="w-[7px] h-[7px] rounded-pill bg-secondary-container"></span>
					<span v-if="profile" class="whitespace-nowrap font-mono text-[12.5px] font-bold text-on-surface-variant">{{ t('level.short', { level: profile.level.level }) }} · {{ t('common.xp', { xp: formatNumber(profile.xp) }) }}</span>
					<BaseSkeleton v-else width="44px" height="0.8em" />
				</div>
				<RouterLink :to="{ name: 'profile' }" class="flex no-underline rounded-pill focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary" :aria-label="t('dashboard.yourProfile')">
					<BaseAvatar v-if="profile" :name="profile.username" :src="apiAssetUrl(profile.avatarUrl)" size="md" variant="gradient" />
					<BaseSkeleton v-else shape="circle" width="36px" height="36px" />
				</RouterLink>
				<button type="button" class="inline-flex items-center gap-1.5 whitespace-nowrap border-none bg-transparent text-outline font-[inherit] font-bold text-sm cursor-pointer p-0 hover:text-on-surface" @click="logout">
					<BaseIcon name="logout" :size="16" />
					<span class="max-[480px]:sr-only">{{ t('dashboard.logout') }}</span>
				</button>
			</div>
		</header>

		<main id="main" class="flex-1 w-full max-w-[1180px] mx-auto p-8 max-[720px]:px-4 max-[720px]:py-5" tabindex="-1">
			<BaseAlert v-if="error" size="md" @retry="loadProfile">{{ error }}</BaseAlert>
			<RouterView v-else :profile="profile" @profile-updated="profile = $event" />
		</main>

		<AchievementToasts />

		<footer class="flex flex-wrap justify-center gap-x-5 gap-y-2 px-8 pt-5 pb-7 max-[720px]:px-4 max-[720px]:pt-4 max-[720px]:pb-6">
			<RouterLink to="/privacy" class="text-[12.5px] font-semibold text-outline no-underline hover:text-on-surface">{{ t('common.privacyPolicy') }}</RouterLink>
			<RouterLink to="/terms" class="text-[12.5px] font-semibold text-outline no-underline hover:text-on-surface">{{ t('common.termsOfService') }}</RouterLink>
		</footer>
	</div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { apiAssetUrl } from '../../api/client';
import { fetchProfile, type Profile } from '../../api/users';
import { logout } from '../../auth/logout';
import { useHeartbeat } from '../../composables/useHeartbeat';
import BaseAlert from '../base/BaseAlert.vue';
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseIcon from '../base/BaseIcon.vue';
import LanguageSwitcher from '../LanguageSwitcher.vue';
import { t } from '../../i18n';
import { formatNumber } from '../../utils/format';
import BaseSkeleton from '../base/BaseSkeleton.vue';
import AchievementToasts from './AchievementToasts.vue';

// Navigation tabs; RouterLink adds .active to the current one.
const TAB =
	'shrink-0 whitespace-nowrap text-center no-underline px-[18px] py-2 border-none rounded-sm bg-transparent text-outline font-[inherit] font-bold text-[13.5px] cursor-pointer transition-[color,background,box-shadow] duration-150 ease-[ease] max-[720px]:flex-1 max-[480px]:px-1.5 [&.active]:bg-surface-raised [&.active]:text-primary [&.active]:font-extrabold [&.active]:shadow-md';

useHeartbeat();

const profile = ref<Profile | null>(null);
const error = ref('');

async function loadProfile() {
	error.value = '';
	try {
		profile.value = await fetchProfile();
	} catch {
		error.value = t('dashboard.loadError');
	}
}

onMounted(loadProfile);
</script>
