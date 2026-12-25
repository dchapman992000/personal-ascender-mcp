#!/usr/bin/env python3
"""Create a values-free summary of a ParentPortal login capture."""

import argparse
import base64
import binascii
import json
import re
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import parse_qsl, unquote, urlsplit


GRADE_PATHS = {
    "/parentportal/grades/getcyclegrades",
    "/parentportal/grades/getcyclecontent",
}

# Only generic labels can survive. Header cells can also contain student data.
COLUMN_LABELS = {
    "assignment", "assignment name", "average", "category", "classwork",
    "comments", "cycle", "date", "date assigned", "date due", "description",
    "dropped", "due", "due date", "earned points", "extra credit", "grade",
    "homework", "late", "max points", "missing", "name", "notes", "points",
    "points earned", "points possible", "possible points", "quiz", "quizzes",
    "score", "status", "test", "tests", "total", "type", "weight",
    "weighted average",
}


def redact_path(path):
    parts = path.split("/")
    for index, part in enumerate(parts):
        decoded = unquote(part)
        previous = parts[index - 1].lower() if index else ""
        if decoded and previous in {"getstudentpicture", "student", "students"}:
            parts[index] = "STUDENT_ID"
        elif re.fullmatch(r"\d+(?:\.[a-zA-Z]{2,5})?|[\da-fA-F-]{24,}|(?=[\w-]{8,}$)(?=.*\d)[\w-]+", decoded):
            parts[index] = "REDACTED_ID"
    return "/".join(parts)


def url_shape(url):
    parsed = urlsplit(url)
    return {
        "path": redact_path(parsed.path) or "/",
        "query_fields": sorted({name for name, _ in parse_qsl(
            parsed.query, keep_blank_values=True
        )}),
    }


def cookie_names(message, header_name):
    names = {cookie["name"] for cookie in message.get("cookies", [])}
    for header in message.get("headers", []):
        if header["name"].lower() != header_name:
            continue
        pairs = header["value"].split(";") if header_name == "cookie" else [
            header["value"].split(";", 1)[0]
        ]
        names.update(pair.split("=", 1)[0].strip() for pair in pairs if "=" in pair)
    return sorted(names)


class LoginForms(HTMLParser):
    def __init__(self):
        super().__init__()
        self.forms = []
        self.current = None

    def handle_starttag(self, tag, attrs):
        attributes = dict(attrs)
        if tag == "form":
            self.current = {
                "action": url_shape(attributes.get("action") or ""),
                "method": (attributes.get("method") or "get").upper(),
                "fields": [],
            }
            self.forms.append(self.current)
        if self.current is not None and tag in ("input", "button", "select", "textarea"):
            if name := attributes.get("name"):
                self.current["fields"].append({
                    "name": name,
                    "hidden": attributes.get("type", "").lower() == "hidden",
                })

    def handle_endtag(self, tag):
        if tag == "form":
            self.current = None


def submitted_fields(post):
    names = {parameter["name"] for parameter in post.get("params", [])}
    mime = post.get("mimeType", "").split(";", 1)[0].strip().lower()
    body = post.get("text", "")
    if mime == "application/x-www-form-urlencoded":
        names.update(name for name, _ in parse_qsl(body, keep_blank_values=True))
    if mime == "application/json" and body:
        try:
            data = json.loads(body)
        except ValueError:
            data = None
        if isinstance(data, dict):
            names.update(data)
    return sorted(names)


class HTMLStructure(HTMLParser):
    """Keep HTML tag order and structural attributes with bounded values."""

    def __init__(self, keep_column_labels=False):
        super().__init__()
        self.parts = []
        self.keep_column_labels = keep_column_labels
        self.in_table_head = False
        self.header_text = None

    def handle_starttag(self, tag, attrs):
        if tag in {"script", "style"}:
            return
        if tag == "thead":
            self.in_table_head = True
        if self.keep_column_labels and (tag == "th" or tag == "td" and self.in_table_head):
            self.header_text = []
        attributes = "".join(
            f' {name}="{int(value)}"'
            for name, value in attrs
            if name in {"colspan", "rowspan"} and value
            and re.fullmatch(r"[0-9]{1,2}", value)
        )
        self.parts.append(f"<{tag}{attributes}>")

    def handle_endtag(self, tag):
        if tag == "thead":
            self.in_table_head = False
        if tag in {"td", "th"} and self.header_text is not None:
            label = " ".join("".join(self.header_text).split()).casefold()
            if label:
                self.parts.append(label if label in COLUMN_LABELS else "Sample")
            self.header_text = None
        if tag not in {"script", "style"}:
            self.parts.append(f"</{tag}>")

    def handle_data(self, data):
        if self.header_text is not None:
            self.header_text.append(data)
        elif data.strip() and (not self.parts or self.parts[-1] != "Sample"):
            self.parts.append("Sample")


def html_structure(body, keep_column_labels=False):
    parser = HTMLStructure(keep_column_labels)
    parser.feed(body)
    parser.close()
    return "".join(parser.parts)


def synthetic_json(value):
    if isinstance(value, dict):
        result = {}
        for key, child in value.items():
            synthetic_key = redact_path(key)
            if synthetic_key != key or not re.fullmatch(r"[a-zA-Z_][\w.-]*", key):
                synthetic_key = f"SAMPLE_KEY_{len(result) + 1}"
                while synthetic_key in value:
                    synthetic_key += "_"
            result[synthetic_key] = synthetic_json(child)
        return result
    if isinstance(value, list):
        return [synthetic_json(item) for item in value]
    if isinstance(value, str):
        return html_structure(value) if value.lstrip().startswith("<") else "Sample"
    return {bool: False, int: 0, float: 0.0}.get(type(value))


def grade_response(content, keep_column_labels=False):
    mime = content.get("mimeType", "").split(";", 1)[0].lower().strip()
    body = content.get("text")
    if not body:
        return {"format": "unavailable"}
    if content.get("encoding") == "base64":
        try:
            body = base64.b64decode(body, validate=True).decode("utf-8")
        except (binascii.Error, UnicodeError):
            return {"format": "unavailable"}
    elif content.get("encoding"):
        return {"format": "unavailable"}

    if mime in {"text/html", "application/xhtml+xml"} or body.lstrip().startswith("<"):
        return {"format": "html", "sample": html_structure(body, keep_column_labels)}
    try:
        return {"format": "json", "sample": synthetic_json(json.loads(body))}
    except ValueError:
        return {"format": "unavailable"}


def summarize(entry):
    request, response = entry["request"], entry["response"]
    post = request.get("postData", {})
    content = response.get("content", {})
    forms = LoginForms()
    if content.get("mimeType", "").split(";", 1)[0].lower() == "text/html":
        if not content.get("encoding"):
            forms.feed(content.get("text", ""))
            forms.close()

    redirect = response.get("redirectURL") or next(
        (header["value"] for header in response.get("headers", [])
         if header["name"].lower() == "location"), ""
    )
    summary = {
        "method": request["method"],
        "target": url_shape(request["url"]),
        "status": response["status"],
        "request_content_type": post.get("mimeType", "").split(";", 1)[0],
        "submitted_fields": submitted_fields(post),
        "sent_cookie_names": cookie_names(request, "cookie"),
        "set_cookie_names": cookie_names(response, "set-cookie"),
        "csrf_header_names": sorted({
            header["name"].lower()
            for message in (request, response)
            for header in message.get("headers", [])
            if re.search(r"csrf|xsrf|verificationtoken", header["name"], re.I)
        }),
        "html_forms": forms.forms,
        "redirect": url_shape(redirect) if redirect else None,
    }
    path = urlsplit(request["url"]).path.rstrip("/").lower()
    if path in GRADE_PATHS:
        summary["grade_response"] = grade_response(
            content, keep_column_labels=path.endswith("/getcyclecontent")
        )
    return summary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--host", required=True, help="ParentPortal hostname, without scheme")
    args = parser.parse_args()

    entries = json.loads(args.capture.read_text(encoding="utf-8"))["log"]["entries"]
    summary = [
        summarize(entry) for entry in entries
        if urlsplit(entry["request"]["url"]).hostname == args.host.lower()
    ]
    if not summary:
        parser.error("no requests matched --host")
    with args.output.open("x", encoding="utf-8") as output:
        json.dump(summary, output, indent=2)
        output.write("\n")


if __name__ == "__main__":
    main()
