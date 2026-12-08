<template>
	<LegalLayout title="Privacy Policy" updated="December 3, 2026">
		<p>
			This policy explains which personal data LingoDash collects when you use it, why we need it,
			who it is shared with and what rights you have. We only collect what the game needs to work.
		</p>

		<h2>1. Who we are</h2>
		<p>
			LingoDash is a multiplayer language-learning game built by a team of students as part of the
			ft_transcendence project of the 42 curriculum at 42 Heilbronn, Germany. It is a non-commercial
			student project. The project team is responsible for the processing of your data described here.
		</p>
		<p>
			You can reach the team through the project repository:
			<a :href="repoUrl" target="_blank" rel="noopener noreferrer">github.com/yousefkh2/ft_transcendence</a>.
		</p>

		<h2>2. Data we collect</h2>
		<h3>Account data</h3>
		<ul>
			<li>Your username and email address.</li>
			<li>
				Your password, which we never store in readable form. It is saved only as a salted bcrypt hash, so
				nobody on the team can see it.
			</li>
			<li>The date your account was created.</li>
			<li>The language you are learning.</li>
			<li>
				Your profile picture, if you upload one. Your browser shrinks it to a small square before the upload,
				and our server saves it again without metadata such as the location where a photo was taken. You can
				remove it at any time on your profile page.
			</li>
		</ul>
		<h3>Game and progress data</h3>
		<ul>
			<li>Your XP.</li>
			<li>The rounds you play: game mode, language, start and end time, your role and the result.</li>
			<li>The achievements you unlock and when you unlocked them.</li>
			<li>
				The corrections you get after a round (what you said, a better version and a short explanation), if
				the live transcript was on. See section 3.
			</li>
		</ul>
		<h3>Friends and chat</h3>
		<ul>
			<li>Friend requests you send or receive, their status and the date they were made.</li>
			<li>
				The chat messages you send to and receive from your friends, when they were sent and whether they
				have been read. Only you and the friend you are chatting with can read them.
			</li>
		</ul>
		<h3>Online status</h3>
		<ul>
			<li>
				While LingoDash is open in your browser, it tells our server about every 30 seconds that you are
				online. We only store the time of the last of these signals, not a history.
			</li>
		</ul>
		<h3>Data stored in your browser</h3>
		<ul>
			<li>
				After you log in, a login token is saved in your browser's local storage so you stay logged in. It
				expires after 24 hours and is removed when you log out.
			</li>
			<li>
				The interface language you choose, so LingoDash opens in it next time. It stays in your browser and
				is never sent to our server.
			</li>
		</ul>
		<p>
			LingoDash does <strong>not</strong> use cookies, analytics, advertising or any other tracking tools.
		</p>

		<h2>3. Your voice</h2>
		<p>
			Speaking is the core of the game. When you join a lobby and enable your microphone, a voice call is
			set up between you and the other player in that lobby. The audio goes <strong>directly from your
			browser to the other player's browser</strong> (peer-to-peer, using WebRTC). Our server only passes
			on the technical messages needed to connect the two browsers; it never receives your audio.
		</p>
		<ul>
			<li>We do <strong>not</strong> record or store your audio.</li>
			<li>Only the other player in your lobby can hear you.</li>
			<li>
				Because the connection is direct, the other player's browser can see your network (IP) address,
				as with any voice call.
			</li>
		</ul>
		<p>You decide when your microphone is on. Your browser always asks for permission first.</p>
		<h3>Live transcript and corrections</h3>
		<p>
			When this feature is switched on for LingoDash, what you say <strong>during a round</strong> is turned into
			text so both players can read the conversation and you can get corrections afterwards:
		</p>
		<ul>
			<li>
				While a round runs, your browser sends your microphone audio to <strong>Soniox</strong> (USA), a
				speech recognition service, which turns it into text. Only your own microphone is sent from your browser,
				and only during the round. Our server never receives your audio. According to its privacy policy, Soniox
				does not store audio sent for live transcription and does not use it to train its models.
			</li>
			<li>
				The text of each sentence goes to our server, which shows it to you and the other player. Our server
				keeps the conversation of a round in memory only, for up to 30 minutes after the round, and never writes
				it to the database.
			</li>
			<li>
				After the round, our server sends that conversation (with the two usernames and roles) to
				<strong>OpenAI</strong> (USA), which writes up to 3 corrections for you. These corrections are saved in
				your account.
			</li>
			<li>
				OpenAI processes this data for us under its API terms. According to its API data policy, it does not
				use data sent through its API to train its models.
			</li>
			<li>Muting your microphone also stops the transcript of your voice.</li>
		</ul>

		<h2>4. Why we use your data</h2>
		<ul>
			<li>To create your account and log you in.</li>
			<li>To run game rounds, match you with other players and keep track of your XP and rounds.</li>
			<li>To let you add friends, see your friends list and see which friends are online.</li>
			<li>To connect the voice call between the two players of a lobby.</li>
			<li>To show the live transcript of a round and give you corrections after it.</li>
			<li>To keep the service secure, for example by protecting accounts against misuse.</li>
		</ul>
		<p>
			Under the EU General Data Protection Regulation (GDPR), we process this data because it is needed to
			provide the service you signed up for (Art. 6(1)(b) GDPR) and, for security measures, because of our
			legitimate interest in a safe service (Art. 6(1)(f) GDPR).
		</p>

		<h2>5. Who can see your data</h2>
		<ul>
			<li>
				Other players can see your username and your profile picture, for example in rounds, friend lists and
				friend requests. The picture has its own web address so it can be shown on pages, which means anyone who
				has that address can open it.
			</li>
			<li>
				Logged-in players can open your public profile. It shows your username, XP, the language you are
				learning, the date you joined, whether you are online or when you were last online, and your game
				stats (rounds played, wins and losses). Your email and
				your detailed match history stay private.
			</li>
			<li>Your friends can see that you are friends with them.</li>
			<li>Your email address and password hash are never shown to other players.</li>
			<li>The project team can access the database to run and maintain LingoDash.</li>
			<li>The other player in your lobby hears your voice while your microphone is on, as described in section 3.</li>
			<li>
				The other player in your lobby sees the transcript of what you say during a round. Your corrections are
				only shown to you.
			</li>
			<li>
				When the live transcript is on, Soniox receives your voice and OpenAI receives the round's conversation
				(section 3).
			</li>
		</ul>
		<p>We never sell your data or share it for advertising.</p>

		<h2>6. Storage and security</h2>
		<p>
			Your data is stored in a PostgreSQL database run by the project team. Passwords are hashed with
			bcrypt, login tokens expire after 24 hours, and the connection between your browser and LingoDash is
			encrypted with HTTPS.
		</p>

		<h2>7. How long we keep your data</h2>
		<p>
			We keep your data for as long as your account exists. You can delete your account yourself at any
			time on your profile page (Dashboard, then Profile, then Delete account). Your profile, profile
			picture, friendships, chat messages, achievements, corrections and your entries in past rounds are
			deleted right away. The conversation of a round is never stored in the database: it disappears from our
			server's memory at most 30 minutes after the round. Finished rounds you played stay in
			the other player's match history, without any link to your account.
		</p>

		<h2>8. Your rights</h2>
		<p>Under the GDPR you have the right to:</p>
		<ul>
			<li>get a copy of the data we hold about you,</li>
			<li>have incorrect data corrected,</li>
			<li>have your account and data deleted,</li>
			<li>restrict or object to certain processing,</li>
			<li>receive your data in a portable format.</li>
		</ul>
		<p>
			You can delete your account yourself as described in section 7. To use any of the other rights,
			contact the team through the project repository linked in section 1. You can also file a complaint with a data protection authority, for example the State Commissioner for
			Data Protection and Freedom of Information Baden-Württemberg.
		</p>

		<h2>9. Age requirement</h2>
		<p>You must be at least 16 years old to create a LingoDash account.</p>

		<h2>10. Changes to this policy</h2>
		<p>
			If LingoDash starts collecting new data or uses it in a new way, we will update this page and the date
			at the top.
		</p>

		<p>
			See also our <RouterLink to="/terms">Terms of Service</RouterLink>.
		</p>
	</LegalLayout>
</template>

<script setup lang="ts">
import LegalLayout from './LegalLayout.vue';

const repoUrl = 'https://github.com/yousefkh2/ft_transcendence';
</script>
