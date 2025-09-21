"use client";

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { MoreHorizontal, MapPin, Calendar, Clock, Check, X } from "lucide-react";
import { useSnapshot } from "valtio";
import { userStore, scheduleStore } from "@/store";
import { useEffect, useState } from "react";
import { getCurrentUser } from "@/apis/user";
import { getSchedules, getScheduleStats } from "@/apis/schedules";
import { format } from "date-fns-tz";
import { formatTimeToString } from "@/lib/utils";
import { Schedule } from "@/types/models/schedules";
import { useRouter, useParams } from "next/navigation";
import CheckInButton from "@/components/schedules/checkin-btn";
import CompletionDialog from "@/components/schedules/completion-dialog";
import CheckOutButton from "@/components/schedules/checkout-btn";

export default function Home() {
    const router = useRouter();

    const userSnap = useSnapshot(userStore);
    const scheduleSnap = useSnapshot(scheduleStore);
    const [showCompletionDialog, setShowCompletionDialog] = useState(false);
    const [selectedSchedule, setSelectedSchedule] = useState<Schedule | null>(null);

    useEffect(() => {
        const loadData = async () => {
            try {
                userStore.setLoading(true);
                scheduleStore.setLoading(true);

                // Load user data
                const user = await getCurrentUser();
                userStore.setUser(user);

                // Load schedules and metrics
                const [schedules, metrics] = await Promise.all([
                    getSchedules(),
                    getScheduleStats(),
                ]);

                scheduleStore.setSchedules(schedules.data!);
                scheduleStore.setMetrics(metrics.data!);
            } catch (error) {
                console.error("Failed to load dashboard data:", error);
            } finally {
                userStore.setLoading(false);
                scheduleStore.setLoading(false);
            }
        };

        loadData();
    }, []);

    const getStatusBadge = (status: string) => {
        switch (status) {
            case "scheduled":
                return (
                    <Badge
                        variant="secondary"
                        className="bg-gray-100 text-gray-700 hover:bg-gray-100"
                    >
                        Scheduled
                    </Badge>
                );
            case "in_progress":
                return (
                    <Badge className="bg-orange-100 text-orange-700 hover:bg-orange-100">
                        In-progress
                    </Badge>
                );
            case "completed":
                return (
                    <Badge className="bg-green-100 text-green-700 hover:bg-green-100">
                        Completed
                    </Badge>
                );
            case "cancelled":
                return (
                    <Badge className="bg-red-100 text-red-700 hover:bg-red-100">Cancelled</Badge>
                );
            case "missed":
                return <Badge className="bg-red-100 text-red-700 hover:bg-red-100">Missed</Badge>;
            default:
                return <Badge variant="secondary">Unknown</Badge>;
        }
    };

    const handleClockOut = (schedule: Schedule) => {
        setSelectedSchedule(schedule);
        setShowCompletionDialog(true);
    };

    const getActionButton = (schedule: Schedule) => {
        switch (schedule.status) {
            case "scheduled":
                return (
                    <CheckInButton
                        scheduleID={schedule.id}
                        occurrenceID={schedule.occurrence_id}
                        onCheckIn={() => handleScheduleRoute(schedule)}
                    />
                );
            case "in_progress":
                return (
                    <div className="flex gap-2">
                        <Button
                            variant="outline"
                            className="text-teal-700 border-teal-700 hover:bg-teal-50 bg-transparent cursor-pointer"
                            onClick={(e) => {
                                e.stopPropagation();
                                handleScheduleRoute(schedule);
                            }}
                        >
                            View Progress
                        </Button>

                        <CheckOutButton
                            scheduleID={schedule.id}
                            occurrenceID={schedule.occurrence_id}
                            onCheckOut={() => handleClockOut(schedule)}
                        />
                    </div>
                );
            case "completed":
                return (
                    <Button
                        variant="outline"
                        className="text-teal-700 border-teal-700 hover:bg-teal-50 bg-transparent cursor-pointer"
                        onClick={(e) => {
                            e.stopPropagation();
                            handleScheduleRoute(schedule);
                        }}
                    >
                        View Report
                    </Button>
                );
            default:
                return null;
        }
    };

    const handleGoHome = () => {
        setShowCompletionDialog(false);
        setSelectedSchedule(null);
        window.location.reload();
    };

    const handleScheduleRoute = (schedule: Schedule) => {
        router.push(`/schedule/${schedule.id}/occurrence/${schedule.occurrence_id}`);
    };

    if (scheduleSnap.isLoading || userSnap.isLoading) {
        return (
            <div className="min-h-screen bg-gray-50 flex items-center justify-center">
                <div className="text-center">
                    <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-600 mx-auto mb-4"></div>
                    <p className="text-gray-600">Loading dashboard...</p>
                </div>
            </div>
        );
    }

    return (
        <div className="min-h-screen bg-gray-50">
            {/* Header */}
            <header className="bg-white border-b border-gray-200 px-6 py-4">
                <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                        <div className="w-8 h-8 bg-teal-600 rounded flex items-center justify-center">
                            <span className="text-white text-sm font-bold">🏥</span>
                        </div>
                        <span className="text-xl font-semibold text-gray-900">Careviah</span>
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
            <main className="px-6 py-6">
                {/* Dashboard Title */}
                <h1 className="text-2xl font-semibold text-gray-900 mb-6">Dashboard</h1>

                {/* Metrics Cards */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
                    <Card className="bg-white">
                        <CardContent className="p-6 text-center">
                            <div className="text-3xl font-bold text-red-600 mb-2">
                                {scheduleSnap.metrics?.total_missed_schedules || 0}
                            </div>
                            <div className="text-sm text-gray-600">Missed Scheduled</div>
                        </CardContent>
                    </Card>
                    <Card className="bg-white">
                        <CardContent className="p-6 text-center">
                            <div className="text-3xl font-bold text-orange-600 mb-2">
                                {scheduleSnap.metrics?.total_upcoming_today_schedules || 0}
                            </div>
                            <div className="text-sm text-gray-600">
                                Upcoming Today&apos;s Schedule
                            </div>
                        </CardContent>
                    </Card>
                    <Card className="bg-white">
                        <CardContent className="p-6 text-center">
                            <div className="text-3xl font-bold text-green-600 mb-2">
                                {scheduleSnap.metrics?.total_todays_completed_schedules || 0}
                            </div>
                            <div className="text-sm text-gray-600">
                                Today&apos;s Completed Schedule
                            </div>
                        </CardContent>
                    </Card>
                </div>

                {/* Schedule Section */}
                <div className="bg-white rounded-lg shadow-sm">
                    <div className="px-6 py-4 border-b border-gray-200">
                        <div className="flex items-center gap-2">
                            <h2 className="text-lg font-semibold text-gray-900">Schedule</h2>
                            <div className="w-4 h-4 bg-blue-500 rounded-full flex items-center justify-center">
                                <span className="text-white text-xs">i</span>
                            </div>
                        </div>
                    </div>

                    {/* Schedule Items */}
                    <div className="divide-y divide-gray-100">
                        {scheduleSnap.schedules.map((schedule) => {
                            const startTime = formatTimeToString(
                                schedule.start_time,
                                schedule.time_zone
                            );
                            const endTime = formatTimeToString(
                                schedule.end_time,
                                schedule.time_zone
                            );

                            return (
                                <div
                                    key={schedule.occurrence_id}
                                    onClick={() => handleScheduleRoute(schedule)}
                                    className="block p-6 hover:bg-gray-50 transition-colors cursor-pointer"
                                >
                                    <div className="flex items-start justify-between mb-4">
                                        <div className="flex items-center gap-3">
                                            <Avatar className="w-10 h-10">
                                                <AvatarImage
                                                    src={
                                                        schedule.User?.avatar_url ||
                                                        "/placeholder.svg"
                                                    }
                                                />
                                                <AvatarFallback className="bg-gray-300 text-gray-700">
                                                    {schedule.User?.name
                                                        .split(" ")
                                                        .map((n) => n[0])
                                                        .join("")}
                                                </AvatarFallback>
                                            </Avatar>
                                            <div>
                                                <div className="font-medium text-gray-900">
                                                    {schedule.User?.name}
                                                </div>
                                                <div className="text-sm text-gray-500">
                                                    {schedule.name}
                                                </div>
                                            </div>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            {getStatusBadge(schedule.status)}
                                            <Button variant="ghost" size="sm">
                                                <MoreHorizontal className="w-4 h-4  text-black" />
                                            </Button>
                                        </div>
                                    </div>
                                    <div className="flex items-center gap-2 text-sm text-gray-600 mb-4">
                                        <MapPin className="w-4 h-4" />
                                        <span>{schedule.address}</span>
                                    </div>
                                    <div className="bg-blue-50 rounded-lg p-4">
                                        <div className="flex items-center justify-between">
                                            <div className="flex items-center gap-4">
                                                <div className="flex items-center gap-2">
                                                    <Calendar className="w-4 h-4 text-blue-600" />
                                                    <span className="text-sm text-gray-700">
                                                        {format(
                                                            schedule.start_date,
                                                            "EEE, dd MMM yyyy",
                                                            { timeZone: schedule.time_zone }
                                                        )}
                                                    </span>
                                                </div>
                                                <div className="flex items-center gap-2">
                                                    <Clock className="w-4 h-4 text-blue-600" />
                                                    <span className="text-sm text-gray-700">
                                                        {startTime} - {endTime}
                                                    </span>
                                                </div>
                                            </div>
                                            {getActionButton(schedule)}
                                        </div>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                </div>

                {/* Footer */}
                <footer className="text-center text-sm text-gray-500 mt-8">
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
