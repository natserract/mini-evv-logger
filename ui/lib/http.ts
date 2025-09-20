import wretch from "wretch";
import { env } from "@/lib/env";

export const api = (url: string) =>
    wretch(env.API_BASE_URL, {
        cache: "no-store",
        mode: "cors",
    })
        .url(url)
        .errorType("json");
