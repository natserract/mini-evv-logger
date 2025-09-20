import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
    return twMerge(clsx(inputs));
}

type Meta = {
    currentPage: number;
    prevPage: number;
    nextPage: number;
    totalPages: number;
    totalCount: number;
};

type Success<T> = {
    data: T;
    message: string;
    error: null;
    meta?: Meta;
};

type Failure<E> = {
    data: null;
    message: string;
    error: E;
};

export type Result<T, E = Error> = Success<T> | Failure<E>;

/**
 * Wraps a promise and returns a result object with the data or error
 * @param promise - The promise to wrap
 * @returns A result object with the data or error
 */
export const tryCatch = async <T, E = Error>(promise: Promise<T>): Promise<Result<T, E>> => {
    try {
        const response = (await promise) as Success<T>;
        return { ...response, data: response.data, error: null };
    } catch (error) {
        return { data: null, message: JSON.stringify(error), error: error as E };
    }
};
