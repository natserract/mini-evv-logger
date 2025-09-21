import { useState } from "react";

import { Button } from "@/components/ui/button";
import { cancelVisit } from "@/apis/schedules";

type Props = {
    scheduleID: string;
    occurrenceID: string;
    text?: string;
    onCancel?: () => void;
};

export default function CancelCheckInButton({
    text = "Cancel Clock-In",
    scheduleID,
    occurrenceID,
    onCancel,
}: Props) {
    const [loading, setLoading] = useState(false);

    const handleCancel = async (e: any) => {
        e.stopPropagation();

        try {
            setLoading(true);

            const response = await cancelVisit(scheduleID, occurrenceID);
            console.log("Canceling check-in successful:", response);

            if (onCancel) {
                onCancel();
            }
        } catch (error) {
            console.error("Error canceling check-in:", error);
            window.alert("An error occurred while canceling check-in.");
        } finally {
            setLoading(false);
        }
    };

    return (
        <Button
            variant="outline"
            onClick={handleCancel}
            className="border-gray-300 text-gray-700 hover:bg-gray-50 px-6 py-3 bg-transparent cursor-pointer"
        >
            {loading ? "Loading..." : text}
        </Button>
    );
}
