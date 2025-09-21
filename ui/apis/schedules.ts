import { api } from "@/lib/http";
import { tryCatch } from "@/lib/utils";
import type {
    CheckInRequest,
    CheckOutRequest,
    GetScheduleResponse,
    GetSchedulesResponse,
    GetScheduleStatsResponse,
} from "@/types/models/schedules";

export const getSchedules = async () => {
    return tryCatch(api("/v1/schedules").get().json<GetSchedulesResponse>());
};

export const getScheduleById = async (id: string, occurrenceId: string) => {
    return tryCatch(
        api(`/v1/schedules/${id}/occurrences/${occurrenceId}`).get().json<GetScheduleResponse>()
    );
};

export const getScheduleStats = async () => {
    return tryCatch(api("/v1/schedules/stats").get().json<GetScheduleStatsResponse>());
};

export const checkIn = async (scheduleId: string, occurrenceId: string, data: CheckInRequest) => {
    return tryCatch(
        api(`/v1/schedules/${scheduleId}/occurrences/${occurrenceId}/start`).post(data).json()
    );
};

export const checkOut = async (scheduleId: string, occurrenceId: string, data: CheckOutRequest) => {
    return tryCatch(
        api(`/v1/schedules/${scheduleId}/occurrences/${occurrenceId}/end`).post(data).json()
    );
};

export const cancelVisit = async (scheduleId: string, occurrenceId: string) => {
    return tryCatch(
        api(`/v1/schedules/${scheduleId}/occurrences/${occurrenceId}/cancel`).post().json()
    );
};
