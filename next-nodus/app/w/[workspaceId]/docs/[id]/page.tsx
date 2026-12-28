import type { Metadata } from "next";
import { Suspense } from "react";
import { DocView } from "@/features/doc";

export const metadata: Metadata = { title: "Doc" };

// Not awaited here: that would tie the shared app shell to one URL.
const DocPage = ({ params }: PageProps<"/w/[workspaceId]/docs/[id]">) => (
  <Suspense>
    <DocView params={params} />
  </Suspense>
);

export default DocPage;
