import type { PageLoad } from './$types';
import snapshots from '$lib/data/latest.json';

export const prerender = true;

export type Hero = {
	hero: string;
	time_played_sec: number;
	games_played: number;
	games_won: number;
	win_pct: number;
	elims_per_life: number;
	deaths_per_10_min: number;
	playtime_share: number;
};

export type Snapshot = {
	battletag: string;
	username: string;
	avatar: string;
	title: string;
	endorsement: number;
	gamemode: 'quickplay' | 'competitive';
	snapshot_date: string;
	total_time_sec: number;
	total_games_played: number;
	total_games_won: number;
	total_win_pct: number;
	heroes: Hero[];
};

export const load: PageLoad = () => {
	return { snapshots: snapshots as Snapshot[] };
};