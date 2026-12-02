<template>
	<div class="bg-surface text-on-surface font-display min-h-screen">
		<Navbar @open-auth="openAuth" />
		<main id="main" tabindex="-1">
			<Hero @open-auth="openAuth" />
			<HowItWorks />
			<GameModesPreview />
			<Gamification />
		</main>
		<Footer />
		<AuthModal v-model:open="authOpen" v-model:tab="authTab" />
	</div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import AuthModal from './landing/AuthModal.vue';
import Footer from './landing/Footer.vue';
import GameModesPreview from './landing/GameModesPreview.vue';
import Gamification from './landing/Gamification.vue';
import Hero from './landing/Hero.vue';
import HowItWorks from './landing/HowItWorks.vue';
import Navbar from './landing/Navbar.vue';

const authOpen = ref(false);
const authTab = ref<'login' | 'register'>('login');

function openAuth(tab: 'login' | 'register') {
	authTab.value = tab;
	authOpen.value = true;
}
</script>
