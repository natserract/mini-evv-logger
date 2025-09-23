"use client";

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { ArrowLeft, Calendar, Clock, Mail, Phone, MapPin, Check, X } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useRouter, useParams } from "next/navigation";
import { useSnapshot } from "valtio";
import { userStore, scheduleStore } from "@/store";
import { getScheduleById } from "@/apis/schedules";
import { format } from "date-fns-tz";
import { formatTimeToString } from "@/lib/utils";
import CheckInButton from "@/components/schedules/checkin-btn";
import CancelCheckInButton from "@/components/schedules/cancel-checkin-btn";
import CheckOutButton from "@/components/schedules/checkout-btn";
import CompletionDialog from "@/components/schedules/completion-dialog";
import { Schedule } from "@/types/models/schedules";
import { updateTaskProgress } from "@/apis/tasks";
import { UpdateTaskProgressRequest } from "@/types/models/tasks";

export default function ScheduleDetails() {
    const router = useRouter();
    const params = useParams();
    const scheduleId = params.schedule_id as string;
    const occurrenceId = params.occurrence_id as string;

    const userSnap = useSnapshot(userStore);
    const scheduleSnap = useSnapshot(scheduleStore);
    const [selectedSchedule, setSelectedSchedule] = useState<Schedule | null>(null);
    const [reason, setReason] = useState<string>("");

    const loadData = useCallback(async () => {
        try {
            scheduleStore.setLoading(true);

            const schedule = await getScheduleById(scheduleId, occurrenceId);
            scheduleStore.setSchedule(schedule.data!);
            setSelectedSchedule(schedule.data!);
        } catch (error) {
            console.error("Error loading schedule:", error);
        } finally {
            scheduleStore.setLoading(false);
        }
    }, [scheduleId, occurrenceId]);

    useEffect(() => {
        loadData();
    }, [loadData]);

    const [showCompletionDialog, setShowCompletionDialog] = useState(false);

    if (!scheduleSnap.schedule) {
        return <div>Schedule not found</div>;
    }

    if (scheduleSnap.isLoading || userSnap.isLoading) {
        return (
            <div className="min-h-screen bg-gray-50 flex items-center justify-center">
                <div className="text-center">
                    <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-600 mx-auto mb-4"></div>
                    <p className="text-gray-600">Loading data...</p>
                </div>
            </div>
        );
    }

    const handleTaskAction = async (taskId: string, action: "complete" | "cancel") => {
        try {
            const response = await updateTaskProgress(taskId, {
                event: action,
                ...(action === "cancel" && {
                    notes: reason,
                }),
            });
            await loadData();
        } catch (error) {
            console.error(error);
            window.alert("An error occurred while updating the task progress.");
        }
    };

    const handleReasonChange = (taskId: string, reason: string) => {
        setReason(reason);
    };

    const handleClockOut = () => {
        setShowCompletionDialog(true);
    };

    const handleGoHome = () => {
        setShowCompletionDialog(false);
        setSelectedSchedule(null);
        router.push("/");
    };

    return (
        <div className="min-h-screen bg-gray-50">
            {/* Header */}
            <header className="bg-white border-b border-gray-200 px-6 py-4">
                <div className="flex items-center justify-between">
                    <div className="flex items-center gap-4">
                        <Link
                            href="/"
                            className="flex items-center gap-2 text-gray-600 hover:text-gray-900"
                        >
                            <ArrowLeft className="w-5 h-5" />
                            <span className="text-lg font-medium">Schedule Details</span>
                        </Link>
                    </div>
                    <div className="flex items-center gap-2">
                        <Avatar className="w-8 h-8">
                            <AvatarImage src={userSnap.currentUser?.avatar || "/placeholder.svg"} />
                            <AvatarFallback className="bg-gray-300 text-gray-700 text-sm">
                                {userSnap.currentUser?.name
                                    .split(" ")
                                    .map((n) => n[0])
                                    .join("")}
                            </AvatarFallback>
                        </Avatar>
                        <div className="text-sm">
                            <div className="font-medium text-gray-900">
                                {userSnap.currentUser?.name}
                            </div>
                            <div className="text-gray-500 text-xs">Managing Healthcare</div>
                        </div>
                    </div>
                </div>
            </header>

            {/* Main Content */}
            <main className="px-6 py-6 max-w-4xl mx-auto">
                {/* Service Header */}
                <div className="text-center mb-8">
                    <h1 className="text-xl font-semibold text-gray-900 mb-4">
                        {scheduleSnap.schedule.name}
                    </h1>
                    <Avatar className="w-16 h-16 mx-auto mb-4">
                        <AvatarImage
                            src={scheduleSnap.schedule.User?.avatar_url || "/placeholder.svg"}
                        />
                        <AvatarFallback className="bg-gray-300 text-gray-700">
                            {scheduleSnap.schedule.User?.name
                                .split(" ")
                                .map((n) => n[0])
                                .join("")}
                        </AvatarFallback>
                    </Avatar>
                    <div className="font-medium text-gray-900">
                        {scheduleSnap.schedule.User?.name}
                    </div>
                </div>

                {/* Date and Time */}
                <div className="bg-blue-50 rounded-lg p-4 mb-6">
                    <div className="flex items-center justify-center gap-8">
                        <div className="flex items-center gap-2">
                            <Calendar className="w-4 h-4 text-blue-600" />
                            <span className="text-sm text-gray-700">
                                {format(scheduleSnap.schedule.start_date, "EEE, dd MMM yyyy", {
                                    timeZone: scheduleSnap.schedule.time_zone,
                                })}
                            </span>
                        </div>
                        <div className="flex items-center gap-2">
                            <Clock className="w-4 h-4 text-blue-600" />
                            <span className="text-sm text-gray-700">
                                {formatTimeToString(scheduleSnap.schedule.start_time)} -{" "}
                                {formatTimeToString(scheduleSnap.schedule.end_time)}
                            </span>
                        </div>
                    </div>
                </div>

                {/* Client Contact */}
                <div className="bg-white rounded-lg p-6 mb-6">
                    <h2 className="font-semibold text-gray-900 mb-4">Client Contact:</h2>
                    <div className="space-y-3">
                        <div className="flex items-center gap-3">
                            <Mail className="w-4 h-4 text-gray-500" />
                            <span className="text-sm text-gray-700">
                                {scheduleSnap.schedule.User?.email}
                            </span>
                        </div>
                        <div className="flex items-center gap-3">
                            <Phone className="w-4 h-4 text-gray-500" />
                            <span className="text-sm text-gray-700">
                                {scheduleSnap.schedule.User?.phone_number}
                            </span>
                        </div>
                    </div>
                </div>

                {/* Address */}
                <div className="bg-white rounded-lg p-6 mb-6">
                    <h2 className="font-semibold text-gray-900 mb-4">Address:</h2>
                    <div className="flex items-start gap-3">
                        <MapPin className="w-4 h-4 text-gray-500 mt-0.5" />
                        <div className="text-sm text-gray-700">
                            <div>{scheduleSnap.schedule.address},</div>
                        </div>
                    </div>
                </div>

                {/* Tasks */}
                <div className="bg-white rounded-lg p-6 mb-6">
                    <h2 className="font-semibold text-gray-900 mb-4">Tasks:</h2>
                    <div className="space-y-6">
                        {scheduleSnap.schedule.Tasks?.map((task) => (
                            <div key={task.id} className="border-l-4 border-gray-200 pl-4">
                                <h3 className="font-medium text-gray-900 mb-2">{task.name}</h3>
                                <p className="text-sm text-gray-600 leading-relaxed mb-4">
                                    {task.description}
                                </p>

                                {scheduleSnap.schedule?.status == "in_progress" && (
                                    <>
                                        <div className="flex items-center gap-4 mb-3">
                                            <button
                                                onClick={() =>
                                                    handleTaskAction(task.id, "complete")
                                                }
                                                className={`flex items-center gap-2 px-3 py-1 rounded text-sm font-medium transition-colors cursor-pointer ${
                                                    task.status === "completed"
                                                        ? "bg-green-100 text-green-700 border border-green-300"
                                                        : "bg-gray-100 text-gray-600 hover:bg-green-50 hover:text-green-600"
                                                }`}
                                            >
                                                <Check className="w-4 h-4" />
                                                Yes
                                            </button>

                                            <span className="text-gray-400">|</span>

                                            <button
                                                onClick={() => handleTaskAction(task.id, "cancel")}
                                                className={`flex items-center gap-2 px-3 py-1 rounded text-sm font-medium transition-colors cursor-pointer ${
                                                    task.status === "cancelled"
                                                        ? "bg-red-100 text-red-700 border border-red-300"
                                                        : "bg-gray-100 text-gray-600 hover:bg-red-50 hover:text-red-600"
                                                }`}
                                            >
                                                <X className="w-4 h-4" />
                                                No
                                            </button>
                                        </div>

                                        {task.status === "cancelled" && (
                                            <div className="mt-3">
                                                <Input
                                                    placeholder="Add reason"
                                                    value={"task.reason"}
                                                    onChange={(e) =>
                                                        handleReasonChange(task.id, e.target.value)
                                                    }
                                                    className="text-sm"
                                                />
                                            </div>
                                        )}
                                    </>
                                )}
                            </div>
                        ))}
                    </div>
                </div>

                {/* Service Notes */}
                <div className="bg-white rounded-lg p-6 mb-8">
                    <h2 className="font-semibold text-gray-900 mb-4">Service Notes</h2>
                    <p className="text-sm text-gray-600 leading-relaxed">
                        {scheduleSnap.schedule.notes || "No notes provided"}
                    </p>
                </div>

                {/* Action Button */}
                <div className="text-center mb-8">
                    {scheduleSnap.schedule.status === "scheduled" && (
                        <CheckInButton
                            scheduleID={scheduleSnap.schedule.id}
                            occurrenceID={scheduleSnap.schedule.occurrence_id}
                            text="Clock In"
                            onCheckIn={() => window.location.reload()}
                        />
                    )}
                    {scheduleSnap.schedule.status === "in_progress" && (
                        <div className="flex items-center justify-center gap-4">
                            <CancelCheckInButton
                                scheduleID={scheduleSnap.schedule.id}
                                occurrenceID={scheduleSnap.schedule.occurrence_id}
                                onCancel={() => handleGoHome()}
                            />

                            <CheckOutButton
                                text="Clock Out"
                                scheduleID={scheduleSnap.schedule.id}
                                occurrenceID={scheduleSnap.schedule.occurrence_id}
                                onCheckOut={() => handleClockOut()}
                            />
                        </div>
                    )}
                </div>

                {/* Footer */}
                <footer className="text-center text-sm text-gray-500">
                    ©2025 Careviah, Inc. All rights reserved.
                </footer>
            </main>

            {/* Completion Dialog */}
            {selectedSchedule && (
                <CompletionDialog
                    open={showCompletionDialog}
                    setOpen={handleGoHome}
                    schedule={selectedSchedule}
                />
            )}
        </div>
    );
}
