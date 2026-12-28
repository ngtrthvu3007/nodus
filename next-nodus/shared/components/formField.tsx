"use client";

import { Form } from "antd";
import { useId, type ReactNode } from "react";

// antd's Form.Item adds these only to fields with a `name`, which ours never have.
export type FormFieldControl = {
  id: string;
  "aria-invalid": boolean;
  "aria-describedby": string | undefined;
};

type FormFieldProps = {
  label: string;
  isLabelHidden?: boolean;
  error?: string | null;
  hint?: string;
  className?: string;
  children: (control: FormFieldControl) => ReactNode;
};

export const FormField = ({ label, isLabelHidden, error, hint, className = "", children }: FormFieldProps) => {
  const id = useId();
  const noteId = `${id}-note`;
  const note = error ?? hint;

  return (
    <Form.Item
      layout="vertical"
      label={label}
      htmlFor={id}
      // On the label column, so a hidden label leaves no gap.
      labelCol={isLabelHidden ? { className: "sr-only" } : undefined}
      validateStatus={error ? "error" : undefined}
      help={note && <span id={noteId}>{note}</span>}
      className={`mb-0 ${className}`}>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": note ? noteId : undefined })}
    </Form.Item>
  );
};
