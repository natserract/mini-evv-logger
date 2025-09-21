import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";
import { format } from "date-fns-tz";
import { differenceInHours } from "date-fns";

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

export const getHoursDifference = (t1: string, t2: string): number => {
    const date1 = new Date(`1970-01-01T${t1}:00`);
    const date2 = new Date(`1970-01-01T${t2}:00`);
    return differenceInHours(date2, date1);
};

export const formatTimeToString = (t: string, timezone = "Asia/Makassar"): string => {
    const date = new Date(`1970-01-01T${t}:00`);
    const time = format(date, "HH.mm", {
        timeZone: timezone,
    });

    return time;
};
