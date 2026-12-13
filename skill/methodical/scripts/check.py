"""Check a workspace against the methodical project standard (references/order.md). It only reads.

    python3 scripts/check.py [--strict] ROOT            every project in ROOT/<category>/<project>
    python3 scripts/check.py [--strict] --project DIR   one project; its category is the parent folder

It checks folder names, each project's manifest and required files, that active projects are repositories, and that
secret-looking files are ignored and untracked. Secrets are judged by their names and never opened. Gaps in the
standard are warnings unless --strict is set; secret safety failures are always errors. Each finding says how to fix
it. Exit 0 with no errors, 1 with at least one, 2 on a usage problem.
"""
import argparse
import os
from pathlib import Path
import re
import stat
import struct
import sys

# The manifest has a deliberately small, ordered vocabulary.
KEYS = ("name", "category", "status", "summary", "test")
STATUSES = {"idea", "active", "paused", "done", "archived"}
FULL_STATUSES = {"active", "paused", "done"}
FULL_FILES = ("PLAN.md", "BUILD-LOG.md", "DECISIONS.md", "AGENTS.md", "MEMORY.md")
# These names indicate secrets without inspecting file contents.
SECRET_NAMES = {"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", ".netrc", ".pgpass"}
SECRET_SUFFIXES = (".pem", ".key", ".p12", ".pfx", ".keystore", ".jks", ".kdbx")
ENV_EXAMPLES = {".env.example", ".env.sample", ".env.template", ".env.dist"}
# These directories are metadata, dependencies, or generated caches.
SKIP_DIRS = {".git", "node_modules", ".venv", "venv", "__pycache__"}
# A copy left beside the real project: a last word such as copy, old or v2, or copy as a word anywhere.
LOOK_ALIKE = re.compile(r"(?:^|-)(?:copy[0-9]*|old|final|backup|v[0-9]+)$|(?:^|-)copy(?:-|$)")


def display(path):
    """Keep each finding on one line even for unusual filesystem names."""
    return str(path).replace("\\", "/").replace("\n", "\\n").replace("\r", "\\r")


def finding(findings, level, path, problem, fix):
    findings.append((level, display(path), problem, fix))


def quoted_path(path):
    """Always quote a project-relative path for the suggested shell command."""
    return "'" + str(path).replace("'", "'\"'\"'") + "'"


def check_name(findings, path, name):
    if not re.fullmatch(r"[a-z0-9]+(?:-[a-z0-9]+)*", name):
        suggestion = re.sub(r"[^a-z0-9-]", "", name.lower().replace(" ", "-").replace("_", "-"))
        suggestion = re.sub(r"-+", "-", suggestion).strip("-") or "project"
        finding(findings, "STANDARD", path, "the folder name is not lowercase with hyphens.",
                "check what depends on the path and get a yes before moving it to " + suggestion + ".")


def check_manifest(project, label, findings):
    path = project / "project.yaml"
    target = label / "project.yaml"
    try:
        if path.is_symlink():
            raise OSError
        lines = path.read_text(encoding="utf-8").splitlines()
    except (OSError, UnicodeError):
        finding(findings, "STANDARD", target, "the manifest cannot be read as text.",
                "restore a readable manifest from assets/project.yaml and fill it in.")
        return "active"
    pairs = []
    for number, line in enumerate(lines, 1):
        if not line.strip():
            continue
        match = re.fullmatch(r"([a-z]+): (\S.*)", line)
        if not match:
            finding(findings, "STANDARD", target, "line {} is not a flat key: value line.".format(number),
                    "use a key and a non-empty value at column 0.")
        else:
            pairs.append(match.groups())
    if tuple(key for key, value in pairs) != KEYS:
        finding(findings, "STANDARD", target, "the keys are missing, repeated, extra, or out of order.",
                "use name, category, status, summary and test once in that order.")
    values = dict(pairs)
    for key, expected in (("name", project.name), ("category", project.parent.name)):
        if values.get(key) != expected:
            finding(findings, "STANDARD", target, "the {} does not match its folder.".format(key),
                    "set {} to the folder name.".format(key))
    status = values.get("status")
    if status not in STATUSES:
        finding(findings, "STANDARD", target, "the status is missing or unknown.",
                "choose idea, active, paused, done or archived.")
        return "active"
    if (status == "archived") != (project.parent.name == "archive"):
        finding(findings, "STANDARD", target, "the archive category and status do not agree.",
                "use archived only for projects in archive; get a yes before moving a project.")
    return status


def git_directory(project):
    marker = project / ".git"
    if marker.is_symlink():
        return None
    if marker.is_dir():
        return marker
    if marker.is_file():
        try:
            text = marker.read_text(encoding="utf-8").strip()
            if text.startswith("gitdir: ") and text[8:].strip():
                directory = Path(text[8:].strip())
                if not directory.is_absolute():
                    directory = project / directory
                if directory.is_dir():
                    return directory
        except (OSError, UnicodeError, ValueError):
            pass
    return None


def index_paths(gitdir):
    """Read index versions 2 through 4, including extended entry flags."""
    index = gitdir / "index"
    try:
        mode = index.lstat().st_mode
    except FileNotFoundError:
        return set()
    if stat.S_ISLNK(mode):
        raise ValueError("linked index")
    if not mode & 0o444:
        raise PermissionError("unreadable index")
    data = index.read_bytes()
    if len(data) < 32 or data[:4] != b"DIRC":
        raise ValueError("invalid index")
    version, count = struct.unpack_from(">II", data, 4)
    if version not in (2, 3, 4):
        raise ValueError("unknown index version")
    pos, previous, paths = 12, b"", set()
    limit = len(data) - 20
    for unused in range(count):
        start = pos
        if pos + 62 > limit:
            raise ValueError("short entry")
        flags = struct.unpack_from(">H", data, pos + 60)[0]
        pos += 62
        if flags & 0x4000:
            if version < 3 or pos + 2 > limit:
                raise ValueError("invalid extended flags")
            pos += 2
        if version == 4:
            if pos >= limit:
                raise ValueError("short path prefix")
            byte = data[pos]
            pos += 1
            remove = byte & 0x7f
            while byte & 0x80:
                if pos >= limit:
                    raise ValueError("short path prefix")
                byte = data[pos]
                pos += 1
                remove = ((remove + 1) << 7) | (byte & 0x7f)
            if remove > len(previous):
                raise ValueError("invalid path prefix")
            prefix = previous[:len(previous) - remove]
        else:
            prefix = b""
        end = data.find(b"\0", pos, limit)
        if end < 0:
            raise ValueError("unterminated path")
        previous = prefix + data[pos:end]
        if not previous:
            raise ValueError("empty path")
        paths.add(os.fsdecode(previous))
        pos = end + 1
        if version != 4:
            padded = start + ((pos - start + 7) // 8) * 8
            if padded > limit or any(data[pos:padded]):
                raise ValueError("invalid padding")
            pos = padded
    return paths


def secret_name(name):
    name = name.lower()
    return (name in SECRET_NAMES or name.endswith(SECRET_SUFFIXES) or
            (name.startswith(".env") and (name == ".env" or name.startswith(".env."))
             and name not in ENV_EXAMPLES))


def glob_regex(pattern):
    """Translate the common Git ignore wildcards without crossing slashes for * and ?."""
    result, i = "", 0
    while i < len(pattern):
        char = pattern[i]
        if char == "*":
            if i + 1 < len(pattern) and pattern[i + 1] == "*":
                i += 1
                if i + 1 < len(pattern) and pattern[i + 1] == "/":
                    result += "(?:.*/)?"
                    i += 1
                else:
                    result += ".*"
            else:
                result += "[^/]*"
        elif char == "?":
            result += "[^/]"
        elif char == "[":
            end = pattern.find("]", i + 1)
            if end < 0:
                result += r"\["
            else:
                group = pattern[i + 1:end]
                if group.startswith("!"):
                    group = "^" + group[1:]
                result += "[" + group.replace("\\", r"\\") + "]"
                i = end
        elif char == "\\" and i + 1 < len(pattern):
            i += 1
            result += re.escape(pattern[i])
        else:
            result += re.escape(char)
        i += 1
    return result


def ignore_rules(path, base):
    if path.is_symlink():
        return []
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except (OSError, UnicodeError):
        return []
    rules = []
    for line in lines:
        line = line.rstrip()
        if not line or line.startswith("#"):
            continue
        negate = line.startswith("!")
        if negate:
            line = line[1:]
        if not line:
            continue
        directory = line.endswith("/")
        line = line.rstrip("/")
        anchored = line.startswith("/") or "/" in line
        line = line.lstrip("/")
        if not line:
            continue
        try:
            expression = re.compile(glob_regex(line))
        except re.error:
            continue
        rules.append((base, expression, anchored, directory, negate))
    return rules


def ignored(project, gitdir, relative):
    parts = relative.parts
    rules = ignore_rules(gitdir / "info" / "exclude", ())
    for depth in range(len(parts)):
        folder = project.joinpath(*parts[:depth])
        rules.extend(ignore_rules(folder / ".gitignore", parts[:depth]))
        candidate = parts[:depth + 1]
        is_dir = depth < len(parts) - 1
        state = False
        for base, expression, anchored, directory, negate in rules:
            if candidate[:len(base)] != base or (directory and not is_dir):
                continue
            local = candidate[len(base):]
            if not local:
                continue
            subject = "/".join(local) if anchored else local[-1]
            if expression.fullmatch(subject):
                state = not negate
        if state:
            return True
    return False


def check_tree(project, label, gitdir, findings):
    tracked = set()
    if gitdir is not None:
        try:
            tracked = index_paths(gitdir)
        except (OSError, ValueError, struct.error):
            finding(findings, "ERROR", gitdir / "index",
                    "the index cannot be read or parsed; secrets may be tracked.",
                    "repair the index and run the check again.")
    for path in sorted(tracked):
        if secret_name(path.rsplit("/", 1)[-1]):
            finding(findings, "ERROR", label / path, "a secret-looking file is tracked.",
                    "run git rm --cached -- {} in the project, add it to .gitignore, and replace the secret; "
                    "history keeps a copy.".format(quoted_path(path)))

    def walk_error(error):
        path = Path(error.filename) if error.filename else project
        try:
            target = label / path.relative_to(project)
        except ValueError:
            target = path
        finding(findings, "ERROR", target, "the folder cannot be opened; secret files may be missed.",
                "make the folder readable and run the check again.")

    for folder, dirs, files in os.walk(str(project), onerror=walk_error, followlinks=False):
        visible = []
        for name in sorted(dirs):
            path = Path(folder) / name
            if name in SKIP_DIRS or path.is_symlink():
                continue
            try:
                mode = path.stat().st_mode
            except OSError as error:
                walk_error(error)
                continue
            if not mode & 0o444 or not mode & 0o111:
                walk_error(PermissionError(13, "unreadable folder", str(path)))
            else:
                visible.append(name)
        dirs[:] = visible
        if "_to-delete" in dirs:
            holding = Path(folder) / "_to-delete"
            finding(findings, "STANDARD", label / holding.relative_to(project),
                    "the holding folder waits for the person to empty it.",
                    "review its contents and let the person decide when to empty it.")
        for name in sorted(files):
            path = Path(folder) / name
            relative = path.relative_to(project)
            if not secret_name(name) or relative.as_posix() in tracked:
                continue
            if gitdir is None:
                finding(findings, "STANDARD", label / relative,
                        "a secret file sits in a folder with no repository.",
                        "ignore it before making a repository.")
            elif not ignored(project, gitdir, relative):
                finding(findings, "ERROR", label / relative, "a secret-looking file is not ignored.",
                        "add it to .gitignore.")


def check_project(project, label, findings):
    check_name(findings, label, project.name)
    if LOOK_ALIKE.search(re.sub(r"[ _]+", "-", project.name.lower())):
        finding(findings, "STANDARD", label, "the name looks like a copy of another project.",
                "compare it by content with the original and keep one.")
    manifest = project / "project.yaml"
    if not manifest.is_file():
        finding(findings, "STANDARD", label, "project.yaml is missing.",
                "copy assets/project.yaml from the skill and fill it in, or move the folder into a project.")
    else:
        status = check_manifest(project, label, findings)
        required = ("README.md", "project.yaml") + (FULL_FILES if status in FULL_STATUSES else ())
        for name in required:
            if not (project / name).is_file():
                finding(findings, "STANDARD", label, name + " is missing.",
                        "copy assets/{} from the skill and fill it in.".format(name))
    gitdir = git_directory(project)
    if gitdir is None and manifest.is_file() and status in FULL_STATUSES:
        finding(findings, "STANDARD", label, "the project has no usable repository.",
                "run git init in the project, then make a first commit.")
    check_tree(project, label, gitdir, findings)


def entries(folder, label, findings):
    try:
        mode = folder.stat().st_mode
        if not mode & 0o444 or not mode & 0o111:
            raise PermissionError("unreadable folder")
        return sorted(folder.iterdir())
    except OSError:
        finding(findings, "ERROR", label, "the folder cannot be opened; secret files may be missed.",
                "make the folder readable and run the check again.")
        return []


def loose_secret(findings, label, name):
    if secret_name(name):
        finding(findings, "STANDARD", label, "a secret file sits in a folder with no repository.",
                "ignore it before making a repository.")


def check_root(root, findings):
    count = 0
    for category in entries(root, root, findings):
        if category.is_symlink():
            continue
        if category.name.startswith("."):
            if category.is_file():
                loose_secret(findings, Path(category.name), category.name)
            continue
        if category.is_dir() and category.name == "_to-delete":
            finding(findings, "STANDARD", Path(category.name), "the holding folder waits for the person to empty it.",
                    "review its contents and let the person decide when to empty it.")
            check_tree(category, Path(category.name), None, findings)
        elif category.is_dir():
            check_name(findings, Path(category.name), category.name)
            for item in entries(category, Path(category.name), findings):
                if item.is_symlink():
                    continue
                label = Path(category.name) / item.name
                if item.name.startswith("."):
                    if item.is_file():
                        loose_secret(findings, label, item.name)
                    continue
                if item.is_dir():
                    count += 1
                    check_project(item, label, findings)
                elif item.name != "README.md":
                    finding(findings, "STANDARD", label, "the file is loose in a category.", "move it into a project after a yes.")
                    loose_secret(findings, label, item.name)
        elif category.name != "README.md":
            finding(findings, "STANDARD", Path(category.name), "the file is loose at the root.", "move it into a project after a yes.")
            loose_secret(findings, Path(category.name), category.name)
    if count == 0:
        finding(findings, "ERROR", root, "no projects were found.",
                "add a project folder under a category, or check one project with --project.")
    return count


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("path", type=Path, help="workspace root or project folder")
    parser.add_argument("--project", action="store_true", help="check one project")
    parser.add_argument("--strict", action="store_true", help="treat gaps in the standard as errors")
    args = parser.parse_args(argv)
    if not args.path.is_dir():
        parser.error("the path must be a folder")
    findings = []
    resolved = args.path.resolve()
    if args.path.is_symlink():     # only the path given; system links such as /tmp are not the person's
        finding(findings, "WARN", args.path,
                "the path is a link to {}.".format(display(resolved)),
                "check the resolved folder and confirm it is the intended target.")
    args.path = resolved     # "." has no name; the checks need the real folder names
    if args.project:
        check_name(findings, Path(args.path.parent.name), args.path.parent.name)
        check_project(args.path, Path(args.path.name), findings)
        count = 1
    else:
        count = check_root(args.path, findings)
    findings = [(("ERROR" if args.strict else "WARN") if level == "STANDARD" else level,
                path, problem, fix) for level, path, problem, fix in findings]
    for level, path, problem, fix in findings:
        print("{} {}: {} Fix: {}".format(level, path, problem, fix))
    errors = sum(level == "ERROR" for level, path, problem, fix in findings)
    warnings = len(findings) - errors
    print("Checked {} {}: {} {}, {} {}.".format(
        count, "project" if count == 1 else "projects", errors, "error" if errors == 1 else "errors",
        warnings, "warning" if warnings == 1 else "warnings"))
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
