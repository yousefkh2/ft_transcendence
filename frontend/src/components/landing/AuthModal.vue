<template>
	<BaseModal v-model:open="open" :labelledby="titleId">
		<!-- The glows reach past the dialog's edges; this layer clips them so they don't make the dialog scroll. -->
		<div class="absolute inset-0 overflow-hidden rounded-[inherit] pointer-events-none z-0" aria-hidden="true">
			<div class="absolute w-[55%] aspect-square rounded-[50%] blur-[30px] pointer-events-none z-0 animate-[glow-pulse_6s_ease-in-out_infinite] motion-reduce:[animation-play-state:paused] -top-[15%] -right-[15%] bg-[radial-gradient(circle,rgba(96,99,238,0.18)_0%,transparent_70%)]"></div>
			<div class="absolute w-[55%] aspect-square rounded-[50%] blur-[30px] pointer-events-none z-0 animate-[glow-pulse_6s_ease-in-out_infinite] motion-reduce:[animation-play-state:paused] -bottom-[15%] -left-[15%] bg-[radial-gradient(circle,rgba(254,166,25,0.14)_0%,transparent_70%)] [animation-delay:3s]"></div>
		</div>

		<div ref="modalEl" class="relative z-[1]">
			<div class="text-center mb-7 [@media(max-height:800px)]:mb-[18px]">
				<BrandBolt class="mt-0 mx-auto mb-4 drop-shadow-[0_8px_14px_rgba(70,72,212,0.35)] [@media(max-height:800px)]:hidden" />
				<h2 :id="titleId" class="text-xl font-extrabold text-on-surface mt-0 mx-0 mb-1.5">{{ tab === 'login' ? t('auth.loginTitle') : t('auth.registerTitle') }}</h2>
				<p class="text-md text-on-surface-variant m-0">
					{{ tab === 'login' ? t('auth.loginSubtitle') : t('auth.registerSubtitle') }}
				</p>
			</div>

			<div class="relative flex p-1 mb-6 rounded-[13px] bg-fill-muted [@media(max-height:800px)]:mb-4">
				<div
					class="absolute top-1 left-1 w-[calc(50%-4px)] h-[calc(100%-8px)] rounded-sm bg-surface-raised shadow-sm transition-transform duration-[280ms] ease-[cubic-bezier(0.2,0.8,0.3,1)]"
					:class="{ 'translate-x-full': tab === 'register' }"
				></div>
				<button
					type="button"
					class="relative z-[1] flex-1 py-2.5 px-0 border-none rounded-sm bg-transparent font-display font-bold text-md cursor-pointer transition-[color] duration-200 ease-[ease]"
					:class="tab === 'login' ? 'text-on-surface' : 'text-on-surface-variant'"
					:aria-pressed="tab === 'login'"
					@click="switchTab('login')"
				>
					{{ t('auth.logIn') }}
				</button>
				<button
					type="button"
					class="relative z-[1] flex-1 py-2.5 px-0 border-none rounded-sm bg-transparent font-display font-bold text-md cursor-pointer transition-[color] duration-200 ease-[ease]"
					:class="tab === 'register' ? 'text-on-surface' : 'text-on-surface-variant'"
					:aria-pressed="tab === 'register'"
					@click="switchTab('register')"
				>
					{{ t('auth.signUp') }}
				</button>
			</div>

			<div class="relative grid overflow-hidden">
				<!-- The forms slide sideways, in the direction of the tab that was picked. -->
				<Transition
					enter-active-class="[transition:transform_0.32s_cubic-bezier(0.2,0.8,0.3,1),opacity_0.32s_ease]"
					leave-active-class="[transition:transform_0.32s_cubic-bezier(0.2,0.8,0.3,1),opacity_0.32s_ease]"
					:enter-from-class="direction === 'forward' ? 'opacity-0 [transform:translateX(28px)]' : 'opacity-0 [transform:translateX(-28px)]'"
					:leave-to-class="direction === 'forward' ? 'opacity-0 [transform:translateX(-28px)]' : 'opacity-0 [transform:translateX(28px)]'"
				>
					<form v-if="tab === 'login'" key="login" class="[grid-area:1/1] flex flex-col gap-3.5 [@media(max-height:800px)]:gap-2" novalidate @submit.prevent="handleLogin">
						<BaseAlert v-if="loginError">{{ loginError }}</BaseAlert>
						<BaseInput
							v-model="loginForm.email"
							:label="t('common.email')"
							type="email"
							autocomplete="email"
							required
							:placeholder="t('auth.emailPlaceholder')"
							:error="loginErrors.email"
						/>
						<BaseInput
							v-model="loginForm.password"
							:label="t('common.password')"
							type="password"
							autocomplete="current-password"
							required
							placeholder="••••••••"
							:error="loginErrors.password"
						/>
						<BaseInput
							v-if="needCode"
							v-model="loginForm.code"
							:label="t('auth.twoFactorCode')"
							type="text"
							inputmode="numeric"
							autocomplete="one-time-code"
							maxlength="6"
							required
							placeholder="123456"
						/>
						<a href="#" class="self-end -mt-1 text-sm font-semibold text-primary no-underline hover:underline" @click.prevent="showForgotNotice = true">{{ t('auth.forgotPassword') }}</a>
						<BaseAlert v-if="showForgotNotice" variant="info" class="-mt-1.5">
							{{ t('auth.forgotNotice') }}
						</BaseAlert>
						<BaseButton type="submit" variant="gradient" size="lg" block class="mt-1" :disabled="loginLoading">
							{{ loginLoading ? t('auth.loggingIn') : t('auth.logIn') }}
						</BaseButton>
						<p class="mt-1 mx-0 mb-0 text-center text-[13.5px] text-on-surface-variant [&_a]:ml-1 [&_a]:text-primary [&_a]:font-bold [&_a]:no-underline [&_a:hover]:underline">
							{{ t('auth.noAccount') }}
							<a href="#" @click.prevent="switchTab('register')">{{ t('auth.signUp') }}</a>
						</p>
					</form>
					<form v-else key="register" class="[grid-area:1/1] flex flex-col gap-3.5 [@media(max-height:800px)]:gap-2" novalidate @submit.prevent="handleRegister">
						<BaseAlert v-if="registerError">{{ registerError }}</BaseAlert>
						<BaseInput
							v-model="registerForm.username"
							:label="t('common.username')"
							type="text"
							autocomplete="username"
							required
:placeholder="t('auth.usernamePlaceholder')"
							:error="registerErrors.username"
						/>
						<BaseInput
							v-model="registerForm.email"
							:label="t('common.email')"
							type="email"
							autocomplete="email"
							required
							:placeholder="t('auth.emailPlaceholder')"
							:error="registerErrors.email"
						/>
						<BaseInput
							v-model="registerForm.password"
							:label="t('common.password')"
							type="password"
							autocomplete="new-password"
							required
							placeholder="••••••••"
							:hint="passwordHint()"
							:error="registerErrors.password"
						/>
						<BaseSelect v-model="registerForm.language" :label="t('common.learningLanguage')" :options="languageOptions" />
						<BaseButton type="submit" variant="gradient" size="lg" block class="mt-1" :disabled="registerLoading">
							{{ registerLoading ? t('auth.creatingAccount') : t('auth.createAccount') }}
						</BaseButton>
						<p class="m-0 text-center text-xs leading-[1.5] text-outline [&_a]:text-on-surface-variant [&_a]:font-semibold">
							{{ t('auth.legalBefore') }}
							<RouterLink to="/terms">{{ t('auth.legalTerms') }}</RouterLink> {{ t('auth.legalAnd') }}
							<RouterLink to="/privacy">{{ t('auth.legalPrivacy') }}</RouterLink>{{ t('auth.legalAfter') }}
						</p>
						<p class="mt-1 mx-0 mb-0 text-center text-[13.5px] text-on-surface-variant [&_a]:ml-1 [&_a]:text-primary [&_a]:font-bold [&_a]:no-underline [&_a:hover]:underline">
							{{ t('auth.haveAccount') }}
							<a href="#" @click.prevent="switchTab('login')">{{ t('auth.logIn') }}</a>
						</p>
					</form>
				</Transition>
			</div>
		</div>
	</BaseModal>
</template>

<script setup lang="ts">
import { computed, nextTick, reactive, ref, useId, watch } from 'vue';
import { useRouter } from 'vue-router';
import { login, register } from '../../api/auth';
import { ApiError } from '../../api/client';
import {
	passwordHint,
	validateEmail,
	validateLoginPassword,
	validateNewPassword,
	validateUsername,
} from '../../validation/rules';
import BaseAlert from '../base/BaseAlert.vue';
import BaseInput from '../base/BaseInput.vue';
import BaseSelect from '../base/BaseSelect.vue';
import { DEFAULT_LEARNING_LANGUAGE, learningLanguageOptions } from '../../constants/languages';
import { t } from '../../i18n';
import BaseButton from '../base/BaseButton.vue';
import BaseModal from '../base/BaseModal.vue';
import BrandBolt from '../base/BrandBolt.vue';

const router = useRouter();

const open = defineModel<boolean>('open', { default: false });
const tab = defineModel<'login' | 'register'>('tab', { default: 'login' });

const direction = ref<'forward' | 'backward'>('forward');
const showForgotNotice = ref(false);

const modalEl = ref<HTMLElement | null>(null);
const titleId = useId();
const languageOptions = computed(learningLanguageOptions);

const loginForm = reactive({ email: '', password: '', code: '' });
// Set once the backend says this account has two-factor login on.
const needCode = ref(false);
const loginErrors = reactive({ email: '', password: '' });
const loginSubmitted = ref(false);
const loginError = ref('');
const loginLoading = ref(false);

const registerForm = reactive({ username: '', email: '', password: '', language: DEFAULT_LEARNING_LANGUAGE });
const registerErrors = reactive({ username: '', email: '', password: '' });
const registerSubmitted = ref(false);
const registerError = ref('');
const registerLoading = ref(false);

function validateLoginForm() {
	loginErrors.email = validateEmail(loginForm.email);
	loginErrors.password = validateLoginPassword(loginForm.password);
	return !loginErrors.email && !loginErrors.password;
}

function validateRegisterForm() {
	registerErrors.username = validateUsername(registerForm.username);
	registerErrors.email = validateEmail(registerForm.email);
	registerErrors.password = validateNewPassword(registerForm.password);
	return !registerErrors.username && !registerErrors.email && !registerErrors.password;
}

// After a first submit attempt, errors update live while the user fixes them.
watch(loginForm, () => loginSubmitted.value && validateLoginForm());
watch(registerForm, () => registerSubmitted.value && validateRegisterForm());

function focusFirstInvalidField() {
	nextTick(() => modalEl.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus());
}

function resetValidation() {
	loginSubmitted.value = false;
	registerSubmitted.value = false;
	Object.assign(loginErrors, { email: '', password: '' });
	Object.assign(registerErrors, { username: '', email: '', password: '' });
}

function switchTab(next: 'login' | 'register') {
	if (next === tab.value) return;
	direction.value = next === 'register' ? 'forward' : 'backward';
	tab.value = next;
	loginError.value = '';
	registerError.value = '';
	showForgotNotice.value = false;
	resetValidation();
}

function close() {
	open.value = false;
}

// However the dialog was closed (button, Escape, click outside, success), it opens clean next time.
watch(open, (isOpen) => {
	if (isOpen) return;
	loginError.value = '';
	needCode.value = false;
	loginForm.code = '';
	registerError.value = '';
	showForgotNotice.value = false;
	resetValidation();
});

async function handleLogin() {
	loginError.value = '';
	loginSubmitted.value = true;
	if (!validateLoginForm()) {
		focusFirstInvalidField();
		return;
	}
	loginLoading.value = true;
	try {
		await login(loginForm.email.trim(), loginForm.password, loginForm.code.trim() || undefined);
		close();
		router.push('/dashboard');
	} catch (err) {
		if (err instanceof ApiError && err.serverMessage === 'two-factor code required') {
			needCode.value = true;
			return;
		}
		loginError.value = err instanceof Error ? err.message : t('common.somethingWentWrong');
	} finally {
		loginLoading.value = false;
	}
}

async function handleRegister() {
	registerError.value = '';
	registerSubmitted.value = true;
	if (!validateRegisterForm()) {
		focusFirstInvalidField();
		return;
	}
	registerLoading.value = true;
	const username = registerForm.username.trim();
	const email = registerForm.email.trim();
	try {
		await register(username, email, registerForm.password, registerForm.language);
		await login(email, registerForm.password);
		close();
		router.push('/dashboard');
	} catch (err) {
		registerError.value = err instanceof Error ? err.message : t('common.somethingWentWrong');
	} finally {
		registerLoading.value = false;
	}
}
</script>
