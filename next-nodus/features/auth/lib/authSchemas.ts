import { z } from "zod";

export const emailSchema = z.email("Enter a valid email.");

// Counted in characters, as the API does, so an accented letter counts once.
export const newPasswordSchema = z.string().refine((password) => {
  const length = [...password].length;
  return length >= 12 && length <= 64;
}, "Use 12 to 64 characters.");
