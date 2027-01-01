"use client";

import { Button, Input } from "antd";
import { useState } from "react";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import type { WorkspaceSummary } from "@/shared/types";
import { useRenameWorkspaceForm } from "../hooks";
import { DeleteWorkspaceDialog } from "./deleteWorkspaceDialog";

const SECTION_TITLE_CLASS = "mb-3 text-ui font-semibold";

export const WorkspaceSettings = ({ workspace }: { workspace: WorkspaceSummary }) => {
  const form = useRenameWorkspaceForm(workspace);
  const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);

  return (
    <>
      <section aria-labelledby="workspace-name-title">
        <h2 id="workspace-name-title" className={SECTION_TITLE_CLASS}>
          Workspace name
        </h2>
        <form noValidate onSubmit={form.submit} className="flex items-start gap-2">
          {/* The heading above already names the field. */}
          <Controller
            name="name"
            control={form.control}
            render={({ field, fieldState }) => (
              <FormField label="Workspace name" isLabelHidden error={fieldState.error?.message} className="flex-1">
                {(control) => <Input {...control} {...field} />}
              </FormField>
            )}
          />
          <Button htmlType="submit" loading={form.isSubmitting} disabled={form.isUnchanged}>
            Save
          </Button>
        </form>
      </section>

      {!workspace.isPersonal && (
        <section aria-labelledby="danger-zone-title">
          <h2 id="danger-zone-title" className={`${SECTION_TITLE_CLASS} text-error`}>
            Delete workspace
          </h2>
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-error px-4 py-3">
            <p className="text-ui text-fg-muted">Deletes every folder, doc and link in this workspace.</p>
            <Button danger onClick={() => setIsDeleteDialogOpen(true)}>
              Delete workspace
            </Button>
          </div>
          <DeleteWorkspaceDialog
            workspace={workspace}
            open={isDeleteDialogOpen}
            onClose={() => setIsDeleteDialogOpen(false)}
          />
        </section>
      )}
    </>
  );
};
