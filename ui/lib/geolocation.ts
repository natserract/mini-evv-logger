import { env } from "@/lib/env";

/**
 * Enum with available location accuracies.
 */
export enum LocationAccuracy {
    /**
     * Accurate to the nearest three kilometers.
     */
    Lowest = 1,
    /**
     * Accurate to the nearest kilometer.
     */
    Low = 2,
    /**
     * Accurate to within one hundred meters.
     */
    Balanced = 3,
    /**
     * Accurate to within ten meters of the desired target.
     */
    High = 4,
    /**
     * The best level of accuracy available.
     */
    Highest = 5,
    /**
     * The highest possible accuracy that uses additional sensor data to facilitate navigation apps.
     */
    BestForNavigation = 6,
}

export type LocationOptions = {
    /**
     * Location manager accuracy. Pass one of `Accuracy` enum values.
     * For low-accuracies the implementation can avoid geolocation providers
     * that consume a significant amount of power (such as GPS).
     *
     * @default LocationAccuracy.Balanced
     */
    accuracy?: LocationAccuracy;
    /**
     * Specifies whether to ask the user to turn on improved accuracy location mode
     * which uses Wi-Fi, cell networks and GPS sensor.
     * @default true
     * @platform android
     */
    mayShowUserSettingsDialog?: boolean;
    /**
     * Minimum time to wait between each update in milliseconds.
     * Default value may depend on `accuracy` option.
     * @platform android
     */
    timeInterval?: number;
    /**
     * Receive updates only when the location has changed by at least this distance in meters.
     * Default value may depend on `accuracy` option.
     */
    distanceInterval?: number;
};

/**
 * Type representing the location object.
 */
export type LocationObject = {
    /**
     * The coordinates of the position.
     */
    coords: LocationObjectCoords;
    /**
     * The time at which this position information was obtained, in milliseconds since epoch.
     */
    timestamp: number;
    /**
     * Whether the location coordinates is mocked or not.
     * @platform android
     */
    mocked?: boolean;
};

/**
 * Type representing the location GPS related data.
 */
export type LocationObjectCoords = {
    /**
     * The latitude in degrees.
     */
    latitude: number;
    /**
     * The longitude in degrees.
     */
    longitude: number;
    /**
     * The altitude in meters above the WGS 84 reference ellipsoid. Can be `null` on Web if it's not available.
     */
    altitude: number | null;
    /**
     * The radius of uncertainty for the location, measured in meters. Can be `null` on Web if it's not available.
     */
    accuracy: number | null;
    /**
     * The accuracy of the altitude value, in meters. Can be `null` on Web if it's not available.
     */
    altitudeAccuracy: number | null;
    /**
     * Horizontal direction of travel of this device, measured in degrees starting at due north and
     * continuing clockwise around the compass. Thus, north is 0 degrees, east is 90 degrees, south is
     * 180 degrees, and so on. Can be `null` on Web if it's not available.
     */
    heading: number | null;
    /**
     * The instantaneous speed of the device in meters per second. Can be `null` on Web if it's not available.
     */
    speed: number | null;
};

/**
 * Converts `GeolocationPosition` to JavaScript object.
 */
function geolocationPositionToJSON(position: LocationObject): LocationObject {
    const { coords, timestamp } = position;
    return {
        coords: {
            latitude: coords.latitude,
            longitude: coords.longitude,
            altitude: coords.altitude,
            accuracy: coords.accuracy,
            altitudeAccuracy: coords.altitudeAccuracy,
            heading: coords.heading,
            speed: coords.speed,
        },
        timestamp,
    };
}

/**
 * Fallback IP-based geolocation using ip-api.com
 */
export async function getIPGeolocation(): Promise<LocationObject> {
    try {
        const response = await fetch("http://ip-api.com/json");
        if (!response.ok) {
            throw new Error(`IP Geolocation HTTP ${response.status}: ${response.statusText}`);
        }
        const data = await response.json();
        if (data.status !== "success") {
            throw new Error("IP Geolocation failed");
        }
        return {
            coords: {
                latitude: data.lat,
                longitude: data.lon,
                altitude: null,
                accuracy: 3000, // Coarse accuracy for IP-based location (3km)
                altitudeAccuracy: null,
                heading: null,
                speed: null,
            },
            timestamp: Date.now(),
        };
    } catch (error) {
        console.error("IP geolocation error:", error);
        return {
            coords: {
                latitude: 0,
                longitude: 0,
                altitude: null,
                accuracy: null,
                altitudeAccuracy: null,
                heading: null,
                speed: null,
            },
            timestamp: Date.now(),
        };
    }
}

export async function getCurrentPositionAsync(options?: LocationOptions): Promise<LocationObject> {
    return new Promise<LocationObject>((resolve, reject) => {
        let lastKnownPosition: LocationObject | null = null;

        const resolver: PositionCallback = (position) => {
            lastKnownPosition = geolocationPositionToJSON(position);
            resolve(lastKnownPosition);
        };
        const errorHandler = async (error: GeolocationPositionError) => {
            console.warn("Browser geolocation failed:", error.message);
            // Fallback to IP-based geolocation
            const ipLocation = await getIPGeolocation();
            if (ipLocation.coords.latitude !== 0 && ipLocation.coords.longitude !== 0) {
                resolve(ipLocation);
            } else {
                reject(new Error("Both browser and IP geolocation failed"));
            }
        };

        navigator.geolocation.getCurrentPosition(resolver, errorHandler, {
            maximumAge: Infinity,
            enableHighAccuracy: (options?.accuracy ?? 0) > LocationAccuracy.Balanced,
            ...options,
        });
    });
}

// Convert coordinates to address
export async function reverseGeocodeAsync(lat: number, lng: number): Promise<string | null> {
    const apiKey = env.GEOCODE_API_KEY || "";
    // Format coordinates to 6 decimal places to ensure consistency
    const formattedLat = lat.toFixed(6);
    const formattedLng = lng.toFixed(6);

    try {
        const response = await fetch(
            `https://geocode.maps.co/reverse?lat=${formattedLat}&lon=${formattedLng}&api_key=${apiKey}`
        );
        if (!response.ok) {
            if (response.status === 429) {
                // Throttle: Wait 1s and retry once
                await new Promise((resolve) => setTimeout(resolve, 1000));
                return reverseGeocodeAsync(lat, lng); // Simple retry
            }
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }
        const data = await response.json();
        return data.display_name || null; // Full formatted address
    } catch (error) {
        console.error("Reverse geocoding error:", error);
        return null;
    }
}

export type PermissionExpiration = "never" | number;

export type PermissionResponse = {
    /**
     * Determines the status of the permission.
     */
    status: PermissionStatus;
    /**
     * Determines time when the permission expires.
     */
    expires: PermissionExpiration;
    /**
     * A convenience boolean that indicates if the permission is granted.
     */
    granted: boolean;
    /**
     * Indicates if user can be asked again for specific permission.
     * If not, one should be directed to the Settings app
     * in order to enable/disable the permission.
     */
    canAskAgain: boolean;
};

export enum PermissionStatus {
    /**
     * User has granted the permission.
     */
    GRANTED = "granted",
    /**
     * User hasn't granted or denied the permission yet.
     */
    UNDETERMINED = "undetermined",
    /**
     * User has denied the permission.
     */
    DENIED = "denied",
}

/**
 * Gets the permission details. The implementation is not very good as it actually requests
 * for the current location, but there is no better way on web so far :(
 */
export async function requestPermissionsAsync(): Promise<PermissionResponse> {
    return new Promise<PermissionResponse>((resolve) => {
        const resolveWithStatus = (status: PermissionStatus) =>
            resolve({
                status,
                granted: status === PermissionStatus.GRANTED,
                canAskAgain: true,
                expires: 0,
            });

        navigator.geolocation.getCurrentPosition(
            () => resolveWithStatus(PermissionStatus.GRANTED),
            ({ code }) => {
                if (code === 1 /* PERMISSION_DENIED */) {
                    resolveWithStatus(PermissionStatus.DENIED);
                } else {
                    resolveWithStatus(PermissionStatus.UNDETERMINED);
                }
            },
            { enableHighAccuracy: false, maximumAge: Infinity }
        );
    });
}

export type DeviceLocation = {
    coords: { latitude: number; longitude: number };
    address: string | null;
};

export async function getDeviceGeolocation(): Promise<DeviceLocation> {
    try {
        const location = await getCurrentPositionAsync();
        const address = await reverseGeocodeAsync(
            location.coords.latitude,
            location.coords.longitude
        );
        return {
            coords: location.coords,
            address,
        };
    } catch (e) {
        console.error("getDeviceGeolocation: failed", {
            safeMessage: e,
        });
        return {
            coords: { latitude: 0, longitude: 0 },
            address: null,
        };
    }
}
