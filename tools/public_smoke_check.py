#!/usr/bin/env python3
"""Verify the public HTTP surface after a deployment.

This is intentionally standard-library only so it can run from a release host
without installing project dependencies. It checks the anonymous routes that
must be reachable before an operational release is accepted.
"""

from __future__ import annotations

import argparse
import re
import sys
from html.parser import HTMLParser
from urllib.error import HTTPError, URLError
from urllib.parse import urljoin, urlparse
from urllib.request import Request, urlopen


class HeadParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.title: list[str] = []
        self.meta: dict[str, str] = {}
        self._in_title = False

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        attrs_map = {key.lower(): value or "" for key, value in attrs}
        if tag.lower() == "title":
            self._in_title = True
        if tag.lower() == "meta":
            name = attrs_map.get("name", "").lower()
            if name:
                self.meta[name] = attrs_map.get("content", "")

    def handle_endtag(self, tag: str) -> None:
        if tag.lower() == "title":
            self._in_title = False

    def handle_data(self, data: str) -> None:
        if self._in_title:
            self.title.append(data)


def fetch(base: str, path: str, timeout: float) -> tuple[int, str, dict[str, str]]:
    url = urljoin(base.rstrip("/") + "/", path.lstrip("/"))
    request = Request(url, headers={"User-Agent": "VSVE-public-smoke-check/1"})
    try:
        with urlopen(request, timeout=timeout) as response:
            body = response.read(4 * 1024 * 1024).decode("utf-8", errors="replace")
            return response.status, body, {k.lower(): v for k, v in response.headers.items()}
    except HTTPError as error:
        body = error.read(4 * 1024 * 1024).decode("utf-8", errors="replace")
        return error.code, body, {k.lower(): v for k, v in error.headers.items()}
    except URLError as error:
        raise RuntimeError(f"{url}: {error.reason}") from error


def check(condition: bool, message: str, failures: list[str]) -> None:
    prefix = "PASS" if condition else "FAIL"
    print(f"[{prefix}] {message}")
    if not condition:
        failures.append(message)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base_url", help="Public origin, for example https://open.vsve.cn")
    parser.add_argument("--timeout", type=float, default=20.0)
    parser.add_argument("--expected-version", help="Expected version text checked at --version-url")
    parser.add_argument("--version-url", default="/health", help="Version/health URL")
    args = parser.parse_args()

    base = args.base_url.rstrip("/") + "/"
    parsed = urlparse(base)
    failures: list[str] = []
    check(parsed.scheme == "https", "public origin uses HTTPS", failures)

    try:
        status, body, _ = fetch(base, "/", args.timeout)
    except RuntimeError as error:
        print(f"[FAIL] homepage request failed: {error}")
        return 1

    head = HeadParser()
    head.feed(body)
    title = "".join(head.title).strip()
    robots = head.meta.get("robots", "").lower()
    check(status == 200, f"homepage status is 200 (got {status})", failures)
    check(title != "", "homepage has a non-empty title", failures)
    check(not title.startswith("403") and "页面不存在" not in title, f"homepage title is not an error page ({title!r})", failures)
    check("noindex" not in robots, f"homepage is indexable ({robots or 'robots meta absent'})", failures)

    for path in ("/pricing", "/docs", "/status"):
        try:
            route_status, _, _ = fetch(base, path, args.timeout)
            check(route_status == 200, f"{path} returns 200 (got {route_status})", failures)
        except RuntimeError as error:
            check(False, f"{path} request failed: {error}", failures)

    try:
        robots_status, robots_body, _ = fetch(base, "/robots.txt", args.timeout)
        sitemap_url = urljoin(base, "sitemap.xml")
        check(robots_status == 200, f"robots.txt returns 200 (got {robots_status})", failures)
        check(sitemap_url in robots_body, "robots.txt publishes the absolute sitemap URL", failures)
    except RuntimeError as error:
        check(False, f"robots.txt request failed: {error}", failures)

    try:
        sitemap_status, sitemap_body, _ = fetch(base, "/sitemap.xml", args.timeout)
        absolute_urls = re.findall(r"<loc>(https?://[^<]+)</loc>", sitemap_body)
        check(sitemap_status == 200, f"sitemap.xml returns 200 (got {sitemap_status})", failures)
        check("<urlset" in sitemap_body or "<sitemapindex" in sitemap_body, "sitemap.xml is XML", failures)
        check(bool(absolute_urls), "sitemap.xml contains absolute URLs", failures)
        if absolute_urls:
            check(all(urlparse(url).netloc == parsed.netloc for url in absolute_urls), "sitemap URLs stay on the public origin", failures)
    except RuntimeError as error:
        check(False, f"sitemap.xml request failed: {error}", failures)

    try:
        version_status, version_body, version_headers = fetch(base, args.version_url, args.timeout)
        check(version_status == 200, f"{args.version_url} returns 200 (got {version_status})", failures)
        if args.expected_version:
            observed = version_body + " " + " ".join(version_headers.values())
            check(args.expected_version in observed, f"{args.version_url} exposes version {args.expected_version}", failures)
        else:
            print(f"[INFO] version check skipped, health endpoint {args.version_url} is reachable")
    except RuntimeError as error:
        check(False, f"{args.version_url} request failed: {error}", failures)

    if failures:
        print(f"\nPublic smoke check failed with {len(failures)} issue(s).")
        return 1
    print("\nPublic smoke check passed.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
