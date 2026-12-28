"use client";

import { Button, Empty, Flex, Skeleton, Typography, type TooltipProps } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";
import { LoadError } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { useWorkspaceId } from "@/shared/hooks";
import type { DocSearchResult } from "@/shared/types";
import { useSearch } from "../hooks";

const { Text, Paragraph } = Typography;

// Typography has no slot for `mark`. `primary-soft` is nearly white on the light theme, hence bg-primary/20.
const MARK_CLASS = "[&_mark]:rounded-sm [&_mark]:bg-primary/20 [&_mark]:px-1 [&_mark]:font-semibold [&_mark]:text-fg";

// Above the row it would cover the search box.
const getTooltip = (title: string): TooltipProps => ({ title, placement: "right" });

const escapeRegExp = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// Splitting on a capture group puts every match at an odd index.
const Highlight = ({ text, keyword }: { text: string; keyword: string }) =>
  text.split(new RegExp(`(${escapeRegExp(keyword)})`, "i")).map((part, index) =>
    index % 2 ? (
      <Text key={index} mark className="[font-size:inherit]">
        {part}
      </Text>
    ) : (
      part
    ),
  );

type ResultItemProps = { doc: DocSearchResult; keyword: string; isActive: boolean; href: string };

// The transparent border keeps rows from shifting.
const ResultItem = ({ doc, keyword, isActive, href }: ResultItemProps) => (
  <li>
    <Link
      href={href}
      aria-current={isActive ? "page" : undefined}
      className="block rounded-md border-l-2 border-transparent px-2 py-2 hover:bg-primary/10 focus-visible:bg-primary/10 aria-[current=page]:border-primary aria-[current=page]:bg-primary/15">
      <Flex vertical>
        <Text strong ellipsis={{ tooltip: getTooltip(doc.title) }} className={`text-link ${MARK_CLASS}`}>
          <Highlight text={doc.title} keyword={keyword} />
        </Text>
        {Boolean(doc.path) && (
          <Text ellipsis={{ tooltip: getTooltip(doc.path) }} className="text-ui-sm text-fg-muted">
            {doc.path}
          </Text>
        )}
        <Paragraph ellipsis={{ rows: 2 }} className={`mb-0 text-ui-sm text-fg-muted ${MARK_CLASS}`}>
          <Highlight text={doc.snippet} keyword={keyword} />
        </Paragraph>
      </Flex>
    </Link>
  </li>
);

type SearchResultsProps = { input: string; onClear: () => void };

export const SearchResults = ({ input, onClear }: SearchResultsProps) => {
  const workspaceId = useWorkspaceId();
  const { id: activeId } = useParams<{ id?: string }>();
  // The API stores composed letters; decomposed Vietnamese would match nothing.
  const keyword = input.trim().normalize("NFC");
  const { data, isPending, isError, refetch, isPlaceholderData, hasNextPage, fetchNextPage, isFetchingNextPage } =
    useSearch(keyword);

  if (isPending) return <Skeleton active title={false} paragraph={{ rows: 4 }} />;
  if (isError) return <LoadError title="Could not search" onRetry={refetch} />;

  if (!data.length) {
    return (
      <div role="status">
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={<span className="wrap-break-word">No docs match &ldquo;{keyword}&rdquo;.</span>}>
          <Button size="small" onClick={onClear}>
            Clear search
          </Button>
        </Empty>
      </div>
    );
  }

  return (
    <div aria-busy={isPlaceholderData} className={isPlaceholderData ? "opacity-60" : undefined}>
      <p role="status" className="sr-only">
        {data.length} {data.length === 1 ? "doc" : "docs"} found{hasNextPage ? ", more available" : ""}
      </p>
      <ul aria-label="Search results">
        {data.map((doc) => (
          <ResultItem
            key={doc.id}
            doc={doc}
            keyword={keyword}
            isActive={doc.id === activeId}
            href={PAGE_ROUTES.doc(workspaceId, doc.id)}
          />
        ))}
      </ul>
      {hasNextPage && (
        <Button block loading={isFetchingNextPage} onClick={() => fetchNextPage()}>
          Load more
        </Button>
      )}
    </div>
  );
};
