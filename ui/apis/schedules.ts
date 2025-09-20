import { api } from "@/lib/http";
import { tryCatch } from "@/lib/utils";
import type {
    GetScheduleResponse,
    GetSchedulesResponse,
    GetScheduleStatsResponse,
} from "@/types/models/schedules";

export const getSchedules = async () => {
    return tryCatch(api("/v1/schedules").get().json<GetSchedulesResponse>());
};

export const getScheduleById = async (id: string) => {
    return tryCatch(api(`/v1/schedules/${id}`).get().json<GetScheduleResponse>());
};

export const getScheduleStats = async () => {
    return tryCatch(api("/v1/schedules/stats").get().json<GetScheduleStatsResponse>());
};
