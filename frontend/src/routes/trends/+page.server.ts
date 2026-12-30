import type { PageServerLoad } from './$types';
import type { History } from '$lib/history';
import type { Seasons } from '$lib/bests';
import type { Snapshot } from '../+page';
import history from '../../../../backend/output/history.json';
import latest from '../../../../backend/output/latest.json';
import seasons from '../../../../backend/output/seasons.json';

// Writes build/trends/index.html instead of trends.html, so plain nginx
// serves /trends/ (and a refresh on it) with no extra config.
export const trailingSlash = 'always';

// Server load: the JSON is read at build time and only the result is
// shipped, instead of bundling history.json into the page's JavaScript.
export const load: PageServerLoad = () => {
	return {
		history: history as unknown as History,
		latest: latest as unknown as Snapshot[],
		seasons: seasons as unknown as Seasons
	};
};
