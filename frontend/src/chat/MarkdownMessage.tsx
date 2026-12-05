import { Browser } from "@wailsio/runtime";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

import { safeExternalURL } from "../shared/links";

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
                  void Browser.OpenURL(safeURL);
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
