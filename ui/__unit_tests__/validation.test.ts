import { describe, test, expect } from "vitest";
import { parseIntSafely } from "@/lib/validation";

describe("parseIntSafely", () => {
    test("should parse currency values with dollar signs and commas correctly", () => {
        expect(parseIntSafely("$1,000")).toBe(1000);
        expect(parseIntSafely("$1,000,000")).toBe(1000000);
        expect(parseIntSafely("$1,234,567")).toBe(1234567);
        expect(parseIntSafely("1,000")).toBe(1000);
        expect(parseIntSafely("1000")).toBe(1000);
        expect(parseIntSafely(1000)).toBe(1000);
    });

    test("should handle edge cases for currency parsing", () => {
        expect(parseIntSafely("$0")).toBe(0);
        expect(parseIntSafely("$0.00")).toBe(0);
        expect(parseIntSafely("$0.50")).toBe(0); // loses decimal part as parseInt is used
        expect(parseIntSafely("$1,234.56")).toBe(1234); // loses decimal part as parseInt is used
        expect(isNaN(parseIntSafely(""))).toBe(true);
        expect(parseIntSafely(null as any)).toBe(null);
        expect(parseIntSafely(undefined as any)).toBe(undefined);
    });

    test("should correctly handle ask amounts in import", () => {
        // Test scenarios that would occur during imports
        expect(parseIntSafely("$5,000")).toBe(5000);
        expect(parseIntSafely("$5000")).toBe(5000);
        expect(parseIntSafely("5,000")).toBe(5000);
        expect(parseIntSafely("5000")).toBe(5000);

        // Test that it doesn't convert currency strings to cents
        expect(parseIntSafely("$50.00")).toBe(50);
        expect(parseIntSafely("$50.99")).toBe(50);

        // Test with real-world examples
        expect(parseIntSafely("$2,700")).toBe(2700);
        expect(parseIntSafely("$500")).toBe(500);
    });
});
