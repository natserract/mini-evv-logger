export interface Task {
    id: string;
    name: string;
    status: string;
    description: string;
}

export type UpdateTaskProgressRequest = {
    event: "start" | "complete" | "cancel";
    notes?: string;
};
