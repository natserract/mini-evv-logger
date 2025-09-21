import { api } from "@/lib/http";
import { tryCatch } from "@/lib/utils";
import { UpdateTaskProgressRequest } from "@/types/models/tasks";

export const updateTaskProgress = async (taskId: string, data: UpdateTaskProgressRequest) => {
    return tryCatch(api(`/v1/tasks/${taskId}/update`).post(data).json());
};
