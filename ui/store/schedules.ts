import { proxy } from "valtio";
import { GetSchedulesResponse, GetScheduleStatsResponse, Schedule } from "@/types/models/schedules";

export const scheduleStore = proxy<{
    schedules: GetSchedulesResponse;
    metrics: GetScheduleStatsResponse | null;
    schedule: Schedule | null;
    isLoading: boolean;
    setSchedules: (schedules: GetSchedulesResponse) => void;
    setMetrics: (metrics: GetScheduleStatsResponse) => void;
    setSchedule: (schedule: Schedule | null) => void;
    setLoading: (loading: boolean) => void;
    updateScheduleInList: (updatedSchedule: Schedule) => void;
}>({
    schedules: [],
    metrics: null,
    schedule: null,
    isLoading: false,
    setSchedules: (schedules: GetSchedulesResponse) => {
        scheduleStore.schedules = schedules;
    },
    setMetrics: (metrics: GetScheduleStatsResponse) => {
        scheduleStore.metrics = metrics;
    },
    setSchedule: (schedule: Schedule | null) => {
        scheduleStore.schedule = schedule;
    },
    setLoading: (loading: boolean) => {
        scheduleStore.isLoading = loading;
    },
    updateScheduleInList: (updatedSchedule: Schedule) => {
        const index = scheduleStore.schedules.findIndex((s) => s.id === updatedSchedule.id);
        if (index !== -1) {
            scheduleStore.schedules[index] = updatedSchedule;
        }
    },
});
