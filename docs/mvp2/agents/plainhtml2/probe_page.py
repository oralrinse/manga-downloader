#!/usr/bin/env python3
"""Compact structural probe for a saved page. No network, stdlib only."""
import json
import re
import sys
from html.parser import HTMLParser


class Collect(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.tags = []  # (tag, attrs dict, text-of-tag-own)
        self.stack = []
        self.text_parts = []

    def handle_starttag(self, tag, attrs):
        d = {}
        for k, v in attrs:
            d.setdefault(k, v if v is not None else "")
        self.tags.append((tag, d, len(self.stack)))
        self.stack.append(tag)

    def handle_startendtag(self, tag, attrs):
        d = {}
        for k, v in attrs:
            d.setdefault(k, v if v is not None else "")
        self.tags.append((tag, d, len(self.stack)))

    def handle_endtag(self, tag):
        for i in range(len(self.stack) - 1, -1, -1):
            if self.stack[i] == tag:
                del self.stack[i:]
                break


def chapter_num(text):
    m = re.search(r'(?i)(?:chapter|chapitre|cap[ií]tulo|ch)\s*\.?\s*(\d+(?:\.\d+)?)', text)
    if m:
        return float(m.group(1))
    m = re.search(r'(?:第\s*(\d+(?:\.\d+)?)\s*[话話章集回])', text)
    if m:
        return float(m.group(1))
    return None


def main(path, kind):
    html = open(path, encoding='utf-8', errors='replace').read()
    p = Collect()
    p.feed(html)
    out = {'bytes': len(html), 'kind': kind}
    t = re.search(r'<title[^>]*>(.*?)</title>', html, re.S | re.I)
    out['title'] = re.sub(r'\s+', ' ', t.group(1)).strip() if t else None

    if kind == 'series':
        # anchors grouped by containing element with id Chapters_List: use
        # regex over the element's own substring (first occurrence).
        idx = html.find('id="Chapters_List"')
        alt = html.find("id='Chapters_List'")
        at = min([i for i in (idx, alt) if i >= 0], default=-1)
        out['chapters_list_id_found'] = at >= 0
        if at >= 0:
            # take the enclosing div: from a bit before id to next </div>
            start = html.rfind('<div', 0, at)
            seg = html[start:start + 600000]
            anchors = re.findall(r'<a\s[^>]*href=["\']([^"\']+)["\'][^>]*>(.*?)</a>', seg, re.S | re.I)
            chapters = []
            for href, label in anchors:
                label = re.sub(r'<[^>]+>', ' ', label)
                label = re.sub(r'\s+', ' ', label).strip()
                n = chapter_num(label)
                if 'chapter-' in href and n is not None:
                    chapters.append((n, href, label))
            out['chapter_anchors_in_list'] = len(chapters)
            out['chapter_unique_hrefs'] = len({c[1] for c in chapters})
            if chapters:
                ns = [c[0] for c in chapters]
                out['chapter_min'] = min(ns)
                out['chapter_max'] = max(ns)
                out['first_rows'] = [{'n': c[0], 'href': c[1], 'label': c[2][:80]} for c in chapters[:2]]
        # all chapter anchors in document
        all_anchors = re.findall(r'<a\s[^>]*href=["\']([^"\']*?chapter-[^"\']*)["\'][^>]*>(.*?)</a>', html, re.S | re.I)
        out['chapter_anchors_document'] = len(all_anchors)
        out['pagination_links'] = len(re.findall(r'(?i)class=["\'][^"\']*page-numbers', html))
        out['has_chapters_ul_after'] = bool(re.search(r'(?s)id=[\'"]Chapters_List[\'"].{0,400}<ul', html))
        # other widget-style lists
        out['widget_latest'] = len(re.findall(r'ceo_latest_comics_widget', html))

    else:  # reader
        imgs = [(d, depth) for tag, d, depth in p.tags if tag == 'img']
        out['img_total'] = len(imgs)
        out['img_with_data_src'] = sum(1 for d, _ in imgs if d.get('data-src', '').strip())
        out['img_src_real'] = sum(1 for d, _ in imgs if d.get('src', '').startswith('http'))
        out['img_src_placeholder'] = sum(1 for d, _ in imgs if 'placeholder' in d.get('src', '').lower())
        out['img_with_uid'] = sum(1 for d, _ in imgs if d.get('uid'))
        out['img_with_data_original'] = sum(1 for d, _ in imgs if d.get('data-original'))
        out['img_data_src_unique'] = len({d.get('data-src') for d, _ in imgs if d.get('data-src', '').startswith('http')})
        out['img_realurl_unique'] = len({(d.get('data-src') or d.get('src')) for d, _ in imgs
                                         if (d.get('data-src') or d.get('src', '')).startswith('http')})
        out['sample_imgs'] = [dict(list(d.items())[:6]) for d, _ in imgs[:3]]
        out['nextpage'] = len(re.findall(r'id=["\']nextPage', html))
        out['readerarea'] = len(re.findall(r'class=["\'][^"\']*readerarea', html))
        # gallery labels like Imagenes 1/10 / Images 1/10
        out['gallery_labels'] = re.findall(r'(?i)((?:im[aá]genes?|images?|p[aá]ginas?)\s*\d+\s*/\s*\d+)', html)[:6]
        out['select_options'] = len(re.findall(r'(?is)<select[^>]*>.*?</select>', html))
        out['page_query_links'] = re.findall(r'href=["\']([^"\']*(?:\?|&)page=\d+[^"\']*)["\']', html)[:8]

    print(json.dumps(out, ensure_ascii=False, indent=1))


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2])
