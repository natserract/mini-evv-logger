import { proxy } from "valtio";

export interface User {
    id: string;
    name: string;
    email: string;
    role: "admin" | "caregiver";
    avatar?: string;
    isLoggedIn: boolean;
}

export const userStore = proxy<{
    currentUser: User | null;
    isLoading: boolean;
    setUser: (user: User | null) => void;
    setLoading: (loading: boolean) => void;
}>({
    currentUser: null,
    isLoading: false,
    setUser: (user: User | null) => {
        userStore.currentUser = user;
    },
    setLoading: (loading: boolean) => {
        userStore.isLoading = loading;
    },
});
