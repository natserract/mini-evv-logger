export const parseIntSafely = (input: string | number) => {
    // parseInt, but first strip $ and , if it's a string
    if (typeof input === "string") {
        return parseInt(input.replace(/[$,]/g, ""));
    }
    return input;
};

export function isValid(value: any) {
    return value !== undefined && value !== null && value !== "" && !Number.isNaN(value);
}

export function isObjectValid(obj: any) {
    return Object.values(obj).every(isValid);
}

export function hasAllKeys(obj: any, requiredKeys: string[]) {
    // eslint-disable-next-line
    return requiredKeys.every((key) => obj.hasOwnProperty(key));
}

export const isObject = (fn: any): fn is object => !isNil(fn) && typeof fn === "object";

export function isArray(obj: any): boolean {
    if (typeof Array.isArray === "undefined") {
        return Object.prototype.toString.call(obj) === "[object Array]";
    } else {
        return Array.isArray(obj);
    }
}

export function hasAllKeysAndNonEmptyValues(obj: any, requiredKeys: string[]) {
    return requiredKeys.every((key) => {
        return (
            // eslint-disable-next-line
            obj.hasOwnProperty(key) &&
            obj[key] !== null &&
            obj[key] !== undefined &&
            obj[key] !== ""
        );
    });
}

export function isNil<T>(value: T) {
    return value === undefined || value === null;
}

export function isString<T>(subject: T) {
    return typeof subject === "string";
}
