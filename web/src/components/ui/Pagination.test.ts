// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { describe, expect, it } from 'vitest';
import { buildPageList } from './Pagination';

describe('buildPageList', () => {
  it('shows every page when the total is small', () => {
    expect(buildPageList(1, 5)).toEqual([1, 2, 3, 4, 5]);
  });

  it('collapses both sides with ellipses for a middle page', () => {
    expect(buildPageList(6, 19)).toEqual([1, '…', 4, 5, 6, 7, 8, '…', 19]);
  });

  it('has no leading ellipsis near the first page', () => {
    expect(buildPageList(1, 19)).toEqual([1, 2, 3, '…', 19]);
  });

  it('has no trailing ellipsis near the last page', () => {
    expect(buildPageList(19, 19)).toEqual([1, '…', 17, 18, 19]);
  });

  it('never duplicates the boundary pages when the window touches them', () => {
    expect(buildPageList(3, 7)).toEqual([1, 2, 3, 4, 5, 6, 7]);
  });

  it('handles a single page', () => {
    expect(buildPageList(1, 1)).toEqual([1]);
  });
});
