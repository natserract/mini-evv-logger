import type { User } from "@/types/models/user";
import type { Task } from "@/types/models/tasks";

export interface Schedule {
    id: string;
    name: string;
    occurrence_id: string;
    status: string;
    start_date: string; // ISO date string
    end_date: string; // ISO date string
    start_time: string;
    end_time: string;
    latitude: number;
    longitude: number;
    address: string;
    city: string;
    region: string;
    state: string;
    country: string;
    post_code: string;
    time_zone: string;
    gmap_iframe: string;

    // Associations
    User?: User;
    Tasks?: Task[];
}

export type GetSchedulesResponse = Omit<Schedule, "Tasks">[];
export type GetScheduleResponse = Schedule;

export type GetScheduleStatsResponse = {
    total_missed_schedules: number;
    total_upcoming_today_schedules: number;
    total_todays_completed_schedules: number;
};
