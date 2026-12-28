import { App } from "antd";
import { ApiError } from "@/shared/libs/httpClient";

// Not an API error: there was no response at all.
const getErrorMessage = (error: unknown) => (error instanceof ApiError ? error.message : "Could not reach the server.");

// antd's `message` cannot sit at the bottom right.
export const useToast = () => {
  const { notification } = App.useApp();

  return {
    success: (title: string) => notification.success({ title }),
    warning: (title: string) => notification.warning({ title }),
    error: (error: unknown) => notification.error({ title: getErrorMessage(error) }),
  };
};
