<template>
	<BaseCard tag="section" aria-labelledby="two-factor-title">
		<h2 id="two-factor-title">{{ t('twoFactor.title') }}</h2>
		<p class="text">{{ on ? t('twoFactor.textOn') : t('twoFactor.textOff') }}</p>

		<BaseButton v-if="!open" variant="outline" size="sm" pill :disabled="saving" @click="start">
			{{ on ? t('twoFactor.disable') : t('twoFactor.start') }}
		</BaseButton>

		<form v-else class="confirm" novalidate @submit.prevent="submit">
			<template v-if="!on">
				<p class="text">{{ t('twoFactor.secretHelp') }}</p>
				<img :src="qr" :alt="t('twoFactor.qrAlt')" width="200" height="200" class="qr" />
				<code class="secret">{{ secret }}</code>
			</template>
			<BaseInput
				v-model="code"
				:label="t('twoFactor.codeLabel')"
				type="text"
				inputmode="numeric"
				autocomplete="one-time-code"
				maxlength="6"
				:error="error"
			/>
			<div class="buttons">
				<BaseButton type="submit" variant="gradient" size="sm" pill :disabled="saving">
					{{ saving ? t('twoFactor.saving') : on ? t('twoFactor.disable') : t('twoFactor.enable') }}
				</BaseButton>
				<BaseButton variant="outline" size="sm" pill :disabled="saving" @click="cancel">{{ t('common.cancel') }}</BaseButton>
			</div>
		</form>
	</BaseCard>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { ApiError } from '../../api/client';
import { disableTwoFactor, enableTwoFactor, newTwoFactorSecret } from '../../api/users';
import BaseButton from '../base/BaseButton.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseInput from '../base/BaseInput.vue';
import { t } from '../../i18n';

const props = defineProps<{ enabled: boolean }>();

const on = ref(props.enabled);
const open = ref(false);
const secret = ref('');
const qr = ref('');
const code = ref('');
const error = ref('');
const saving = ref(false);

function cancel() {
	open.value = false;
	secret.value = '';
	qr.value = '';
	code.value = '';
	error.value = '';
}

async function start() {
	error.value = '';
	if (!on.value) {
		saving.value = true;
		try {
			({ secret: secret.value, qr: qr.value } = await newTwoFactorSecret());
		} catch {
			saving.value = false;
			return;
		}
		saving.value = false;
	}
	open.value = true;
}

async function submit() {
	saving.value = true;
	error.value = '';
	try {
		if (on.value) await disableTwoFactor(code.value.trim());
		else await enableTwoFactor(secret.value, code.value.trim());
		on.value = !on.value;
		cancel();
	} catch (err) {
		error.value = err instanceof ApiError && err.status !== 500 ? err.message : t('twoFactor.error');
	} finally {
		saving.value = false;
	}
}
</script>

<style scoped>
	h2 {
		margin: 0 0 6px;
		font-size: var(--text-lg);
		font-weight: 800;
	}

	.text {
		margin: 0 0 16px;
		max-width: 560px;
		font-size: 13.5px;
		line-height: 1.5;
		color: var(--color-on-surface-variant);
	}

	.qr {
		border-radius: 10px;
		background: #fff;
	}

	.secret {
		display: block;
		padding: 10px 12px;
		border-radius: 10px;
		background: var(--color-fill-muted);
		font-size: var(--text-md);
		letter-spacing: 0.08em;
		word-break: break-all;
		user-select: all;
	}

	.confirm {
		display: grid;
		gap: 14px;
		max-width: 360px;
	}

	.confirm .text {
		margin: 0;
	}

	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}
</style>
