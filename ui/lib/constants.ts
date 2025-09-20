import type { User, Schedule, DashboardMetrics } from "@/store";

export const MOCK_USER: User = {
    id: "1",
    name: "Admin A",
    email: "admin@careviah.com",
    role: "admin",
    avatar: "/admin-profile.png",
    isLoggedIn: true,
};

export const MOCK_SCHEDULES: Schedule[] = [
    {
        id: "1",
        caregiverName: "Melisa Adam",
        serviceName: "Service Name A",
        caregiverAvatar: "/caregiver-profile.jpg",
        location: "Casa Grande Apartment",
        date: "Mon, 15 Jan 2025",
        startTime: "09:00",
        endTime: "10:00",
        status: "scheduled",
        clientEmail: "melissa@gmail.com",
        clientPhone: "+44 123 512 3233",
        address: {
            street: "4333 Willson Street",
            city: "Minneapolis",
            state: "MN",
            zipCode: "55415",
        },
        tasks: [
            {
                id: 1,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 2,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 3,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 4,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
        ],
        serviceNotes:
            "Lorem ipsum dolor sit amet consectetur. Praesent adipiscing malesuada elit vestibulum leo tempus sociis. Sodales libero mauris eu donec tempor in sagittis urna turpis. Vitae at vestibulum convallis volutpat commodo blandit in fusce viverra.",
    },
    {
        id: "2",
        caregiverName: "Melisa Adam",
        serviceName: "Service Name A",
        caregiverAvatar: "/caregiver-profile.jpg",
        location: "Casa Grande Apartment",
        date: "Mon, 15 Jan 2025",
        startTime: "09:00",
        endTime: "10:00",
        status: "in-progress",
        clientEmail: "melissa@gmail.com",
        clientPhone: "+44 123 512 3233",
        address: {
            street: "4333 Willson Street",
            city: "Minneapolis",
            state: "MN",
            zipCode: "55415",
        },
        tasks: [
            {
                id: 1,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 2,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 3,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
            {
                id: 4,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "pending",
            },
        ],
        serviceNotes:
            "Lorem ipsum dolor sit amet consectetur. Praesent adipiscing malesuada elit vestibulum leo tempus sociis. Sodales libero mauris eu donec tempor in sagittis urna turpis.",
        clockInTime: "09:00",
    },
    {
        id: "3",
        caregiverName: "Melisa Adam",
        serviceName: "Service Name A",
        caregiverAvatar: "/caregiver-profile.jpg",
        location: "Casa Grande Apartment",
        date: "Mon, 15 Jan 2025",
        startTime: "09:00",
        endTime: "10:00",
        status: "complete",
        clientEmail: "melissa@gmail.com",
        clientPhone: "+44 123 512 3233",
        address: {
            street: "4333 Willson Street",
            city: "Minneapolis",
            state: "MN",
            zipCode: "55415",
        },
        tasks: [
            {
                id: 1,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "completed",
            },
            {
                id: 2,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "completed",
            },
            {
                id: 3,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "completed",
            },
            {
                id: 4,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "completed",
            },
        ],
        serviceNotes:
            "Lorem ipsum dolor sit amet consectetur. Praesent adipiscing malesuada elit vestibulum leo tempus sociis.",
        clockInTime: "09:00",
        clockOutTime: "10:00",
    },
    {
        id: "4",
        caregiverName: "Melisa Adam",
        serviceName: "Service Name A",
        caregiverAvatar: "/caregiver-profile.jpg",
        location: "Casa Grande Apartment",
        date: "Mon, 15 Jan 2025",
        startTime: "09:00",
        endTime: "10:00",
        status: "canceled",
        clientEmail: "melissa@gmail.com",
        clientPhone: "+44 123 512 3233",
        address: {
            street: "4333 Willson Street",
            city: "Minneapolis",
            state: "MN",
            zipCode: "55415",
        },
        tasks: [
            {
                id: 1,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "cancelled",
                reason: "Client unavailable",
            },
            {
                id: 2,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "cancelled",
                reason: "Client unavailable",
            },
            {
                id: 3,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "cancelled",
                reason: "Client unavailable",
            },
            {
                id: 4,
                name: "Activity Name A",
                description:
                    "Lorem ipsum dolor sit amet consectetur. Est id ullamcorper magna feugiat. Donec sit et nibh sed lacus id. At mauris diam faucibus adipiscing feugiat dui lacinia.",
                status: "cancelled",
                reason: "Client unavailable",
            },
        ],
        serviceNotes:
            "Lorem ipsum dolor sit amet consectetur. Praesent adipiscing malesuada elit vestibulum leo tempus sociis.",
    },
];

export const MOCK_METRICS: DashboardMetrics = {
    missedScheduled: 7,
    upcomingToday: 12,
    completedToday: 5,
};
