import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import {
    getCurrentPositionAsync,
    reverseGeocodeAsync,
    getDeviceGeolocation,
    LocationObject,
    LocationAccuracy,
} from "@/lib/geolocation";

// Mock the environment variable
vi.mock("@/lib/env", () => ({
    env: {
        GEOCODE_API_KEY: "test-api-key",
    },
}));

// Mock navigator.geolocation
const mockGeolocation = {
    getCurrentPosition: vi.fn(),
};

// Mock fetch for IP-based geolocation
const mockIPResponse = {
    status: "success",
    lat: 37.7749,
    lon: -122.4194,
};

// Mock global fetch
const mockFetch = vi.fn();

describe("Geolocation Utility", () => {
    beforeEach(() => {
        // Reset mocks before each test
        vi.clearAllMocks();
        // Use vi.stubGlobal to mock navigator.geolocation
        vi.stubGlobal("navigator", {
            ...global.navigator,
            geolocation: mockGeolocation,
        });
        global.fetch = mockFetch;
    });

    afterEach(() => {
        vi.restoreAllMocks();
    });

    describe("getCurrentPositionAsync", () => {
        it("should return location object when browser geolocation succeeds", async () => {
            const mockPosition: LocationObject = {
                coords: {
                    latitude: 40.7128,
                    longitude: -74.006,
                    altitude: 10,
                    accuracy: 100,
                    altitudeAccuracy: 10,
                    heading: null,
                    speed: null,
                },
                timestamp: 1634567890000,
            };

            mockGeolocation.getCurrentPosition.mockImplementation((success) => {
                success(mockPosition);
            });

            const result = await getCurrentPositionAsync({ accuracy: LocationAccuracy.Balanced });

            expect(mockGeolocation.getCurrentPosition).toHaveBeenCalledWith(
                expect.any(Function),
                expect.any(Function),
                expect.objectContaining({
                    maximumAge: Infinity,
                    enableHighAccuracy: false,
                    accuracy: LocationAccuracy.Balanced,
                })
            );
            expect(result).toEqual(mockPosition);
            expect(result.coords.latitude).toBe(40.7128);
            expect(result.coords.longitude).toBe(-74.006);
        });

        it("should fallback to IP geolocation when browser geolocation fails", async () => {
            mockGeolocation.getCurrentPosition.mockImplementation((success, error) => {
                error(new Error("Geolocation permission denied"));
            });

            mockFetch.mockResolvedValueOnce({
                ok: true,
                json: async () => ({
                    status: "success",
                    lat: 51.5074,
                    lon: -0.1278,
                }),
            });

            const result = await getCurrentPositionAsync();

            expect(mockGeolocation.getCurrentPosition).toHaveBeenCalled();
            expect(mockFetch).toHaveBeenCalledWith("http://ip-api.com/json");
            expect(result.coords.latitude).toBe(51.5074);
            expect(result.coords.longitude).toBe(-0.1278);
            expect(result.coords.accuracy).toBe(3000); // Coarse accuracy for IP-based
        });

        it("should reject if both browser and IP geolocation fail", async () => {
            mockGeolocation.getCurrentPosition.mockImplementation((success, error) => {
                error(new Error("Geolocation permission denied"));
            });

            mockFetch.mockResolvedValueOnce({
                ok: false,
                status: 500,
                statusText: "Server Error",
            });

            await expect(getCurrentPositionAsync()).rejects.toThrow(
                "Both browser and IP geolocation failed"
            );
        });
    });

    describe("getCurrentPositionAsync", () => {
        beforeEach(() => {
            vi.resetAllMocks();

            // Mock navigator.geolocation
            (global as any).navigator = {
                geolocation: {
                    getCurrentPosition: vi.fn(),
                },
            };

            // Mock fetch
            global.fetch = vi.fn(
                () =>
                    Promise.resolve({
                        ok: true,
                        json: () => Promise.resolve(mockIPResponse),
                    }) as any
            );
        });

        it("should return fallback IP location when geolocation fails", async () => {
            // Force geolocation to call the error callback
            (navigator.geolocation.getCurrentPosition as any).mockImplementation(
                (_success: any, error: any) => {
                    error({ code: 1, message: "User denied Geolocation" });
                }
            );

            const location = await getCurrentPositionAsync();

            expect(location.coords.latitude).toBe(mockIPResponse.lat);
            expect(location.coords.longitude).toBe(mockIPResponse.lon);
            expect(location.coords.accuracy).toBe(3000); // from IP fallback
        });
    });
});
