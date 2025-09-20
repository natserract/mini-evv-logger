import type { Schedule, DashboardMetrics, Task } from "@/store";
import { MOCK_SCHEDULES, MOCK_METRICS } from "@/lib/constants";

export const getSchedules = async (): Promise<Schedule[]> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api("/schedules").get().json()

        await new Promise((resolve) => setTimeout(resolve, 600));
        return MOCK_SCHEDULES;
    } catch (error) {
        console.error("Failed to fetch schedules:", error);
        throw error;
    }
};

export const getScheduleById = async (id: string): Promise<Schedule | null> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api(`/schedules/${id}`).get().json()

        await new Promise((resolve) => setTimeout(resolve, 400));
        const schedule = MOCK_SCHEDULES.find((s) => s.id === id);
        return schedule || null;
    } catch (error) {
        console.error("Failed to fetch schedule:", error);
        throw error;
    }
};

export const getDashboardMetrics = async (): Promise<DashboardMetrics> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api("/dashboard/metrics").get().json()

        await new Promise((resolve) => setTimeout(resolve, 300));
        return MOCK_METRICS;
    } catch (error) {
        console.error("Failed to fetch metrics:", error);
        throw error;
    }
};

export const updateScheduleStatus = async (
    id: string,
    status: Schedule["status"]
): Promise<Schedule> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api(`/schedules/${id}/status`).put({ status }).json()

        await new Promise((resolve) => setTimeout(resolve, 500));
        const schedule = MOCK_SCHEDULES.find((s) => s.id === id);
        if (!schedule) throw new Error("Schedule not found");

        return { ...schedule, status };
    } catch (error) {
        console.error("Failed to update schedule status:", error);
        throw error;
    }
};

export const updateTaskStatus = async (
    scheduleId: string,
    taskId: number,
    status: Task["status"],
    reason?: string
): Promise<Task> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api(`/schedules/${scheduleId}/tasks/${taskId}`).put({ status, reason }).json()

        await new Promise((resolve) => setTimeout(resolve, 400));
        const schedule = MOCK_SCHEDULES.find((s) => s.id === scheduleId);
        if (!schedule) throw new Error("Schedule not found");

        const task = schedule.tasks.find((t) => t.id === taskId);
        if (!task) throw new Error("Task not found");

        return { ...task, status, reason };
    } catch (error) {
        console.error("Failed to update task status:", error);
        throw error;
    }
};
