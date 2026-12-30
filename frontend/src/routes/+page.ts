import type { PageLoad } from './$types';
import snapshots from '../../../backend/output/latest.json';
import type { Seasons } from '$lib/bests';
import seasons from '../../../backend/output/seasons.json';


export type RoleRank = { division: string; tier: number; rank_icon: string; tier_icon: string };
export type Ranks = { season: number; tank: RoleRank | null; damage: RoleRank | null; support: RoleRank | null; open: RoleRank | null };


export type Hero = {
	hero: string;
	time_played_sec: number;
	games_played: number;
	games_won: number;
	win_pct: number;
	elims_per_life: number;
	deaths_per_10_min: number;
	playtime_share: number;
	damage_per_10_min: number;
	healing_per_10_min: number;
	final_blows_per_10_min: number;
	weapon_accuracy: number;
	solo_kills_per_10_min: number;
	elims_per_10_min: number;
	off_assists_per_10_min: number; // supports only
	def_assists_per_10_min: number; // supports only
	// Seconds per 10 minutes played.
	obj_time_per_10_min: number;
	obj_contest_per_10_min: number;
	on_fire_per_10_min: number;
};

export type Snapshot = {
	battletag: string;
	username: string;
	avatar: string;
	title: string;
	endorsement: number;
	platform?: 'console' | 'pc'; // missing in files from before platforms: console
	gamemode: 'quickplay' | 'competitive';
	snapshot_date: string;
	total_time_sec: number;
	total_games_played: number;
	total_games_won: number;
	total_win_pct: number;
	heroes: Hero[];
    ranks?: Ranks;
};


export const load: PageLoad = () => {
	return { snapshots: snapshots as Snapshot[], seasons: seasons as unknown as Seasons };
};
