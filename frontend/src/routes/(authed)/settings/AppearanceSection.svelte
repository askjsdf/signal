<script lang="ts">
	import {
		getAvailableLanguages,
		getCurrentLanguage,
		setLanguage,
		t,
		type Language
	} from '$lib/i18n';
	import Section from './Section.svelte';

	let isDark = $state(localStorage.getItem('theme') === 'dark');

	function handleLanguageChange(event: Event) {
		const select = event.target as HTMLSelectElement;
		const selectedLanguage = select.value as Language;
		console.log(`Selected language: ${selectedLanguage}`);
		setLanguage(selectedLanguage);
		location.reload();
	}

	function handleThemeChange(event: Event) {
		const select = event.target as HTMLSelectElement;
		const theme = select.value;
		isDark = theme === 'dark';
		localStorage.setItem('theme', theme);
		document.documentElement.setAttribute('data-theme', theme);
	}
</script>

<Section
	id="appearance"
	title={t('settings.appearance')}
>
	<div class="flex flex-col space-y-4">
		<fieldset class="fieldset">
			<legend class="fieldset-legend">{t('settings.appearance.field.language.label')}</legend>
			<select onchange={handleLanguageChange} value={getCurrentLanguage()} class="select w-full lg:w-auto">
				{#each getAvailableLanguages() as lang}
					<option value={lang.id}>{lang.name}</option>
				{/each}
			</select>
		</fieldset>
		<fieldset class="fieldset">
			<legend class="fieldset-legend">{t('settings.appearance.field.theme.label')}</legend>
			<select onchange={handleThemeChange} value={isDark ? 'dark' : 'light'} class="select w-full lg:w-auto">
				<option value="light">{t('settings.appearance.field.theme.light')}</option>
				<option value="dark">{t('settings.appearance.field.theme.dark')}</option>
			</select>
		</fieldset>
	</div>
</Section>
