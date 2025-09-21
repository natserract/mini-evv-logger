import type { User } from "@/store";
import { MOCK_USER } from "@/lib/constants";

export const getCurrentUser = async (): Promise<User> => {
    try {
        // For now, return mock data after a delay to simulate network request
        await new Promise((resolve) => setTimeout(resolve, 200));
        return MOCK_USER;
    } catch (error) {
        console.error("Failed to fetch user:", error);
        throw error;
    }
};
