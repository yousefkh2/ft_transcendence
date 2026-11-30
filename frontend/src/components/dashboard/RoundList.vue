<template>
	<div class="grid gap-2.5">
		<div v-for="round in rows" :key="round.sessionId" class="flex items-center gap-3.5 px-[15px] py-[13px] rounded-[13px] bg-surface border border-border-subtle">
			<div
				class="w-9 h-9 flex-none rounded-sm grid place-items-center font-mono font-bold text-2xs text-on-primary"
				:class="BADGE_COLORS[round.result]"
				:title="resultLabel(round.result)"
			>
				<BaseIcon v-if="round.result !== 'pending'" :name="round.result === 'won' ? 'check' : 'close'" :size="16" />
				<span v-else aria-hidden="true">-</span>
				<span class="sr-only">{{ resultLabel(round.result) }}</span>
			</div>
			<div class="flex-1 min-w-0">
				<div class="text-md font-bold">{{ round.mode }}</div>
				<div class="text-[12.5px] text-outline">{{ round.details }}</div>
				<div v-if="round.partner" class="text-[12.5px] text-outline wrap-anywhere">
					{{ partnerText.before }}<RouterLink :to="{ name: 'user-profile', params: { username: round.partner } }">{{ round.partner }}</RouterLink>{{ partnerText.after }}
				</div>
				<div v-else class="text-[12.5px] text-outline wrap-anywhere">{{ t('rounds.deletedPartner') }}</div>
			</div>
			<div v-if="round.xp" class="flex-none font-mono text-sm font-bold text-success">+{{ t('common.xp', { xp: formatNumber(round.xp) }) }}</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { MatchHistoryEntry } from '../../api/users';
import { formatDuration, formatLabel, formatWhen, roundResult } from '../../utils/matches';
import { languageName } from '../../constants/languages';
import { formatNumber } from '../../utils/format';
import { t } from '../../i18n';
import BaseIcon from '../base/BaseIcon.vue';

const props = defineProps<{ matches: MatchHistoryEntry[]; showRole?: boolean }>();

// "with {name}": the name becomes a link, so the translated sentence is split around it
// (the name can sit anywhere in the sentence, e.g. "{name} ile" in Turkish).
const NAME_MARK = '\u0000';
const partnerText = computed(() => {
	const [before = '', after = ''] = t('rounds.partner', { name: NAME_MARK }).split(NAME_MARK);
	return { before, after };
});

const BADGE_COLORS = { won: 'bg-success', lost: 'bg-tertiary', pending: 'bg-outline' };

// The badge shows a language-neutral icon; the word is for screen readers and the tooltip.
function resultLabel(result: 'won' | 'lost' | 'pending') {
	return result === 'pending' ? t('rounds.pending') : t(result === 'won' ? 'rounds.won' : 'rounds.lost');
}

const END_REASON_KEYS = {
	solved: 'rounds.endReason.solved',
	time_up: 'rounds.endReason.timeUp',
	out_of_checks: 'rounds.endReason.outOfChecks',
} as const;

// "Today · German · 4:32 played · Time's up", plus the role on the profile page.
function details(m: MatchHistoryEntry) {
	const duration = formatDuration(m.startedAt, m.endedAt);
	const parts = [
		formatWhen(m.startedAt),
		m.lang ? languageName(m.lang) : null,
		duration ? t('rounds.duration', { time: duration }) : null,
		m.endReason ? t(END_REASON_KEYS[m.endReason]) : null,
		props.showRole && m.role ? formatLabel(m.role) : null,
	];
	return parts.filter(Boolean).join(' · ');
}

const rows = computed(() =>
	props.matches.map((m) => ({
		sessionId: m.sessionId,
		result: roundResult(m),
		mode: formatLabel(m.gameMode),
		details: details(m),
		xp: m.xpEarned ?? 0,
		partner: m.partnerUsername,
	})),
);
</script>
