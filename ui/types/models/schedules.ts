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
    notes: string;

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

export type CheckInRequest = {
    // Timestamp
    check_in_time: string; // ISO 8601 date string

    // Location
    latitude: number; // required
    longitude: number; // required
    address: string; // required
    city?: string;
    region?: string;
    state?: string;
    country?: string;
    post_code?: string;
    time_zone?: string;
    gmap_iframe?: string;
};

export type CheckOutRequest = {
    // Timestamp
    check_out_time: string; // ISO 8601 date string

    // Location
    latitude: number; // required
    longitude: number; // required
    address: string; // required
    city?: string;
    region?: string;
    state?: string;
    country?: string;
    post_code?: string;
    time_zone?: string;
    gmap_iframe?: string;
};
