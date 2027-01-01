import { z } from "zod";

const PASSWORD_MIN_LENGTH = 12;
const PASSWORD_MAX_LENGTH = 64;

export const PASSWORD_LENGTH_HINT = `${PASSWORD_MIN_LENGTH} to ${PASSWORD_MAX_LENGTH} characters.`;

const message = {
  invalidEmail: "Enter a valid email.",
  passwordRequired: "Enter your password.",
  passwordLength: `Use ${PASSWORD_MIN_LENGTH} to ${PASSWORD_MAX_LENGTH} characters.`,
};

export const AUTH_MODE = {
  login: "login",
  register: "register",
} as const;

export type AuthMode = (typeof AUTH_MODE)[keyof typeof AUTH_MODE];

const emailSchema = z.string().trim().pipe(z.email(message.invalidEmail));

const newPasswordSchema = z
  .string()
  .min(PASSWORD_MIN_LENGTH, message.passwordLength)
  .max(PASSWORD_MAX_LENGTH, message.passwordLength);

const loginSchema = z.object({
  email: emailSchema,
  password: z.string().min(1, message.passwordRequired),
});

const registerSchema = z.object({
  email: emailSchema,
  password: newPasswordSchema,
});

export const forgotPasswordSchema = z.object({ email: emailSchema });

export const resetPasswordSchema = z.object({ password: newPasswordSchema });

export const AUTH_SCHEMAS = {
  [AUTH_MODE.login]: loginSchema,
  [AUTH_MODE.register]: registerSchema,
};
