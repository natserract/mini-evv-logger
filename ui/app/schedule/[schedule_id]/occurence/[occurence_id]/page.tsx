"use client";

import { useRouter, useParams } from "next/navigation";

export default function OccurencePage() {
    const router = useRouter();
    const params = useParams();
    const { schedule_id, occurence_id } = params;

    return (
        <div>
            <h1>{schedule_id}</h1>
            <p>{occurence_id}</p>
        </div>
    );
}
