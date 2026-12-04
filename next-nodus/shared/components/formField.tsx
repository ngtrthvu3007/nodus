"use client";

import { Form } from "antd";
import { useId, type ReactNode } from "react";

// Ties the input to its label and to the note under it; spread it on an antd Input or Select. Form.Item adds these
// only to a field it manages through `name`, which ours never are.
export type FormFieldControl = {
  id: string;
  "aria-invalid": boolean;
  "aria-describedby": string | undefined;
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

// A labelled field on antd Form.Item, which also gives the input its red border on error.
export const FormField = ({ label, isLabelHidden, error, hint, className = "", children }: FormFieldProps) => {
  const id = useId();
  const noteId = `${id}-note`;
  const note = error ?? hint;

  return (
    <Form.Item
      layout="vertical"
      label={label}
      htmlFor={id}
      // sr-only on the label column, not only its text, so a hidden label leaves no empty space above the input.
      labelCol={isLabelHidden ? { className: "sr-only" } : undefined}
      validateStatus={error ? "error" : undefined}
      help={note && <span id={noteId}>{note}</span>}
      className={`mb-0 ${className}`}>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": note ? noteId : undefined })}
    </Form.Item>
  );
};
