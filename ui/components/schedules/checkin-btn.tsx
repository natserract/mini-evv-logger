import { useState } from "react";

import { Button } from "@/components/ui/button";
import { checkIn } from "@/apis/schedules";
import { CheckInRequest } from "@/types/models/schedules";
import { getDeviceGeolocation } from "@/lib/geolocation";

type Props = {
    scheduleID: string;
    occurrenceID: string;
    text?: string;
    onCheckIn?: () => void;
};

export default function CheckInButton({
    text = "Clock In Now",
    scheduleID,
    occurrenceID,
    onCheckIn,
}: Props) {
    const [loading, setLoading] = useState(false);

    const handleCheckIn = async (e: any) => {
        e.stopPropagation();

        try {
            setLoading(true);

            const geo = await getDeviceGeolocation();
            const payload: CheckInRequest = {
                check_in_time: new Date().toISOString(),
                latitude: geo.coords.latitude,
                longitude: geo.coords.longitude,
                address: geo.address || "",
            };
            const response = await checkIn(scheduleID, occurrenceID, payload);
            console.log("Check-in successful:", response);

            if (onCheckIn) {
                onCheckIn();
            }
        } catch (error) {
            console.error("Error checking in:", error);
            window.alert("An error occurred while checking in.");
        } finally {
            setLoading(false);
        }
    };

    return (
        <Button
            className="bg-teal-700 hover:bg-teal-800 text-white cursor-pointer"
            onClick={handleCheckIn}
            disabled={loading}
        >
            {loading ? "Checking In..." : text}
        </Button>
    );
}
