"use client";

import { useId, type ReactNode } from "react";

// What the input needs to be tied to its label and to the note under it; spread it on an antd Input or Select.
export type FormFieldControl = {
  id: string;
  "aria-invalid": boolean;
  "aria-describedby": string | undefined;
  status: "error" | undefined;
};

type FormFieldProps = {
  label: string;
  // For a field whose label is shown elsewhere (a heading, an inline row): still read by screen readers.
  isLabelHidden?: boolean;
  error?: string | null;
  // Shown under the field while there is no error.
  hint?: string;
  className?: string;
  children: (control: FormFieldControl) => ReactNode;
};

// A labelled field: a screen reader announces the field as invalid and reads its error (or hint) with it.
export const FormField = ({ label, isLabelHidden, error, hint, className = "", children }: FormFieldProps) => {
  const id = useId();
  const noteId = `${id}-note`;
  const note = error ?? hint;

  return (
    <div className={`flex flex-col gap-1 ${className}`}>
      <label htmlFor={id} className={isLabelHidden ? "sr-only" : "text-ui-sm font-medium"}>
        {label}
      </label>
      {children({
        id,
        "aria-invalid": Boolean(error),
        "aria-describedby": note ? noteId : undefined,
        status: error ? "error" : undefined,
      })}
      {note && (
        <p id={noteId} className={`text-ui-sm ${error ? "text-error" : "text-fg-subtle"}`}>
          {note}
        </p>
      )}
    </div>
  );
};
