import { Schedule } from "@/types/models/schedules";
import { Calendar, Clock, Check, X } from "lucide-react";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { format } from "date-fns-tz";
import { formatTimeToString, getHoursDifference } from "@/lib/utils";
import { Button } from "@/components/ui/button";

type Props = {
    open: boolean;
    setOpen: (open: boolean) => void;
    schedule: Schedule;
};

export default function CompletionDialog({ open, setOpen, schedule }: Props) {
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogContent className="sm:max-w-md">
                <div className="flex flex-col items-center text-center p-6">
                    {/* Close button */}
                    <button
                        onClick={() => setOpen(false)}
                        className="absolute right-4 top-4 text-gray-400 hover:text-gray-600"
                    >
                        <X className="w-4 h-4" />
                    </button>

                    {/* Success icon */}
                    <div className="w-16 h-16 bg-orange-500 rounded-full flex items-center justify-center mb-6">
                        <Check className="w-8 h-8 text-white" />
                    </div>

                    {/* Title */}
                    <h2 className="text-xl font-semibold text-gray-900 mb-6">Schedule Completed</h2>

                    {/* Schedule details */}
                    {schedule && (
                        <div className="space-y-2 mb-8">
                            <div className="flex items-center gap-2 text-sm text-gray-600">
                                <Calendar className="w-4 h-4" />
                                <span>
                                    {format(schedule.start_date, "EEE, dd MMM yyyy", {
                                        timeZone: schedule.time_zone,
                                    })}
                                </span>
                            </div>
                            <div className="flex items-center gap-2 text-sm text-gray-600">
                                <Clock className="w-4 h-4" />
                                <span>
                                    {formatTimeToString(schedule.start_time, schedule.time_zone)} -{" "}
                                    {formatTimeToString(schedule.end_time, schedule.time_zone)}{" "}
                                    {schedule.time_zone}
                                </span>
                            </div>
                            <div className="text-xs text-gray-500">
                                ({getHoursDifference(schedule.start_time, schedule.end_time)} Hours)
                            </div>
                        </div>
                    )}

                    {/* Go to Home button */}
                    <Button
                        onClick={() => setOpen(false)}
                        className="w-full bg-teal-700 hover:bg-teal-800 text-white cursor-pointer"
                    >
                        Go to Home
                    </Button>
                </div>
            </DialogContent>
        </Dialog>
    );
}
