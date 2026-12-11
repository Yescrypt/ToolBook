// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useEffect, useRef } from 'react';
import type { PDFDocumentProxy, RenderTask, TextLayer } from 'pdfjs-dist';
import { bookColors } from './model';
import type { BookAnnotation, SelectionDraft, HighlightRect } from './model';
import styles from './pdf.module.css';

export function PdfPage({
  pdf,
  page,
  width,
  marks,
  textMode,
  onSelect,
  onResult,
}: {
  pdf: PDFDocumentProxy;
  page: number;
  width: number;
  marks: BookAnnotation[];
  textMode: boolean;
  onSelect: (draft: SelectionDraft | null) => void;
  onResult: (result: 'text' | 'image' | 'error') => void;
}) {
  const sheet = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const layer = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const paper = sheet.current;
    const target = canvas.current;
    const container = layer.current;
    if (!paper || !target || !container) return;
    let cancelled = false;
    let rendering: RenderTask | undefined;
    let textLayer: TextLayer | undefined;
    async function render(
      paper: HTMLDivElement,
      target: HTMLCanvasElement,
      container: HTMLDivElement,
    ) {
      const [pdfPage, { TextLayer }] = await Promise.all([pdf.getPage(page), import('pdfjs-dist')]);
      if (cancelled) return;
      const viewport = pdfPage.getViewport({
        scale: width / pdfPage.getViewport({ scale: 1 }).width,
      });
      const density = Math.min(
        window.devicePixelRatio || 1,
        2,
        4096 / Math.max(viewport.width, viewport.height),
      );
      target.width = Math.ceil(viewport.width * density);
      target.height = Math.ceil(viewport.height * density);
      paper.style.width = `${viewport.width}px`;
      paper.style.height = `${viewport.height}px`;
      paper.style.setProperty('--scale-factor', String(viewport.scale));
      paper.style.setProperty('--user-unit', String(pdfPage.userUnit));
      container.replaceChildren();

      rendering = pdfPage.render({
        canvas: target,
        viewport,
        transform: [density, 0, 0, density, 0, 0],
      });
      textLayer = new TextLayer({
        textContentSource: pdfPage.streamTextContent(),
        container,
        viewport,
      });
      await Promise.all([rendering.promise, textLayer.render()]);
      if (!cancelled)
        onResult(textLayer.textContentItemsStr.some((text) => text.trim()) ? 'text' : 'image');
    }
    void render(paper, target, container).catch(() => {
      if (!cancelled) onResult('error');
    });
    return () => {
      cancelled = true;
      rendering?.cancel();
      textLayer?.cancel();
    };
  }, [pdf, page, width, onResult]);

  useEffect(() => {
    function select() {
      const selection = window.getSelection();
      const paper = sheet.current;
      const text = layer.current;
      if (!selection || !paper || !text || selection.rangeCount !== 1 || selection.isCollapsed)
        return;
      const range = selection.getRangeAt(0);
      if (!text.contains(range.startContainer) || !text.contains(range.endContainer)) return;
      const bounds = paper.getBoundingClientRect();
      if (!bounds.width || !bounds.height) return;
      const quote = selection.toString().trim();
      if (!quote) return;
      const rects: HighlightRect[] = [];
      for (const rect of range.getClientRects()) {
        const x = Math.max(0, (rect.left - bounds.left) / bounds.width);
        const y = Math.max(0, (rect.top - bounds.top) / bounds.height);
        const right = Math.min(1, (rect.right - bounds.left) / bounds.width);
        const bottom = Math.min(1, (rect.bottom - bounds.top) / bounds.height);
        if (right > x && bottom > y) {
          const next: HighlightRect = [x, y, right - x, bottom - y];
          const previous = rects.at(-1);
          if (
            !previous ||
            next.some((value, index) => Math.abs(value - (previous[index] ?? 0)) > 0.0001)
          )
            rects.push(next);
        }
      }
      if (rects.length && rects.length <= 160 && Array.from(quote).length <= 4000) {
        onSelect({ page, quote, rects });
      } else {
        onSelect(null);
      }
    }
    document.addEventListener('selectionchange', select);
    return () => document.removeEventListener('selectionchange', select);
  }, [page, onSelect]);

  return (
    <div
      ref={sheet}
      className="relative mx-auto isolate min-h-32 rounded-sm bg-white shadow-2xl"
      style={{ width }}
    >
      <canvas
        ref={canvas}
        className={`block h-full w-full rounded-sm ${textMode ? 'invisible' : ''}`}
        aria-hidden="true"
      />
      <div className="pointer-events-none absolute inset-0" aria-hidden="true">
        {marks.flatMap((mark) =>
          mark.rects.map(([x, y, width, height], index) => (
            <span
              key={`${mark.id}:${index}`}
              data-highlight={mark.id}
              className="absolute rounded-xs opacity-40 mix-blend-multiply"
              style={{
                left: `${x * 100}%`,
                top: `${y * 100}%`,
                width: `${width * 100}%`,
                height: `${height * 100}%`,
                backgroundColor: bookColors[mark.color],
              }}
            />
          )),
        )}
      </div>
      <div ref={layer} className={`${styles.textLayer} ${textMode ? styles.textMode : ''}`} />
    </div>
  );
}
