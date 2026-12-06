import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

import { safeExternalURL } from "../shared/links";
import { openExternalURL } from "../shared/services/link-service";

interface MarkdownMessageProps {
  content: string;
}

export function MarkdownMessage({ content }: MarkdownMessageProps) {
  return (
    <div className="markdown-body">
      <ReactMarkdown
        components={{
          a: ({ children, href }) => {
            const safeURL = safeExternalURL(href);
            if (!safeURL) {
              return <span>{children}</span>;
            }
            return (
              <a
                href={safeURL}
                onClick={(event) => {
                  event.preventDefault();
                  void openExternalURL(safeURL).catch(() => {
                    // The Go link boundary already ignored unsafe values.
                  });
                }}
                rel="noreferrer noopener"
              >
                {children}
              </a>
            );
          },
        }}
        remarkPlugins={[remarkGfm]}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}
