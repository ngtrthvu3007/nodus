import type { ImportFailureCode } from "@/shared/types";

// Same limit as the API.
export const MAX_IMPORT_FILES = 20;

export const IMPORT_FAILURE_MESSAGE: Record<ImportFailureCode, string> = {
  invalid_file_type: "Only .md files can be imported.",
  file_too_large: "The file is larger than 1 MB.",
  invalid_encoding: "The file is not UTF-8 text.",
  invalid_title: "The file name leaves no title.",
};
