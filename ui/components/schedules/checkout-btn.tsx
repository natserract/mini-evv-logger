import { useState } from "react";

import { Button } from "@/components/ui/button";
import { checkOut } from "@/apis/schedules";
import { CheckOutRequest } from "@/types/models/schedules";
import { getDeviceGeolocation } from "@/lib/geolocation";

type Props = {
    scheduleID: string;
    occurrenceID: string;
    text?: string;
    onCheckOut?: () => void;
};

export default function CheckOutButton({
    text = "Clock Out Now",
    scheduleID,
    occurrenceID,
    onCheckOut,
}: Props) {
    const [loading, setLoading] = useState(false);

    const handleCheckOut = async (e: any) => {
        e.stopPropagation();

        try {
            setLoading(true);

            const geo = await getDeviceGeolocation();
            const payload: CheckOutRequest = {
                check_out_time: new Date().toISOString(),
                latitude: geo.coords.latitude,
                longitude: geo.coords.longitude,
                address: geo.address || "",
            };
            const response = await checkOut(scheduleID, occurrenceID, payload);
            console.log("Check-out successful:", response);

            if (onCheckOut) {
                onCheckOut();
            }
        } catch (error) {
            console.error("Error checking Out:", error);
            window.alert("An error occurred while checking out.");
        } finally {
            setLoading(false);
        }
    };

    return (
        <Button
            className="bg-teal-700 hover:bg-teal-800 text-white cursor-pointer"
            onClick={handleCheckOut}
            disabled={loading}
        >
            {loading ? "Checking Out..." : text}
        </Button>
    );
}
