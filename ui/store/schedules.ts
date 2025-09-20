import { proxy } from "valtio";

export interface Task {
    id: number;
    name: string;
    description: string;
    status: "pending" | "completed" | "cancelled";
    reason?: string;
}

export interface Schedule {
    id: string;
    caregiverName: string;
    serviceName: string;
    caregiverAvatar?: string;
    location: string;
    date: string;
    startTime: string;
    endTime: string;
    status: "scheduled" | "in-progress" | "complete" | "canceled";
    clientEmail: string;
    clientPhone: string;
    address: {
        street: string;
        city: string;
        state: string;
        zipCode: string;
    };
    tasks: Task[];
    serviceNotes: string;
    clockInTime?: string;
    clockOutTime?: string;
}

export interface DashboardMetrics {
    missedScheduled: number;
    upcomingToday: number;
    completedToday: number;
}

export const scheduleStore = proxy<{
    schedules: Schedule[];
    metrics: DashboardMetrics | null;
    currentSchedule: Schedule | null;
    isLoading: boolean;
    setSchedules: (schedules: Schedule[]) => void;
    setMetrics: (metrics: DashboardMetrics) => void;
    setCurrentSchedule: (schedule: Schedule | null) => void;
    setLoading: (loading: boolean) => void;
    updateScheduleInList: (updatedSchedule: Schedule) => void;
}>({
    schedules: [],
    metrics: null,
    currentSchedule: null,
    isLoading: false,
    setSchedules: (schedules: Schedule[]) => {
        scheduleStore.schedules = schedules;
    },
    setMetrics: (metrics: DashboardMetrics) => {
        scheduleStore.metrics = metrics;
    },
    setCurrentSchedule: (schedule: Schedule | null) => {
        scheduleStore.currentSchedule = schedule;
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
