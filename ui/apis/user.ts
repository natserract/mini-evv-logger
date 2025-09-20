import type { User } from "@/store";
import { MOCK_USER } from "@/lib/constants";

export const getCurrentUser = async (): Promise<User> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api("/auth/me").get().json()

        // For now, return mock data after a delay to simulate network request
        await new Promise((resolve) => setTimeout(resolve, 500));
        return MOCK_USER;
    } catch (error) {
        console.error("Failed to fetch user:", error);
        throw error;
    }
};

export const loginUser = async (email: string, password: string): Promise<User> => {
    try {
        // Simulate API call - in real app this would be:
        // return await api("/auth/login").post({ email, password }).json()

        await new Promise((resolve) => setTimeout(resolve, 800));
        return { ...MOCK_USER, email };
    } catch (error) {
        console.error("Failed to login:", error);
        throw error;
    }
};

export const logoutUser = async (): Promise<void> => {
    try {
        // Simulate API call - in real app this would be:
        // await api("/auth/logout").post()

        await new Promise((resolve) => setTimeout(resolve, 300));
    } catch (error) {
        console.error("Failed to logout:", error);
        throw error;
    }
};
