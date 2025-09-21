"use client";
import { requestPermissionsAsync } from "@/lib/geolocation";
import { useEffect } from "react";

export default function LocationPermission() {
    useEffect(() => {
        requestPermissionsAsync();
    }, []);

    return <></>;
}
