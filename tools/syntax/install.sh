#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

show_usage() {
  echo "Usage: $0 [--vscode|--cursor]"
  echo ""
  echo "Install Boq syntax highlighting for various editors:"
  echo "  --vscode    Install extension for VSCode"
  echo "  --cursor    Install extension for Cursor"
  echo ""
  echo "You can specify multiple editors at once."
  echo "If no option is provided, usage information is displayed."
  exit 1
}

copy_extension_files() {
  local ext_dir="$1"

  mkdir -p "$ext_dir/syntaxes"
  mkdir -p "$ext_dir/icons"

  cp "$SCRIPT_DIR/vscode/package.json" "$ext_dir/"
  cp "$SCRIPT_DIR/vscode/language-configuration.json" "$ext_dir/"
  cp "$SCRIPT_DIR/vscode/syntaxes/boq.tmLanguage.json" "$ext_dir/syntaxes/"
  cp "$SCRIPT_DIR/icons/boq-icon-light.png" "$ext_dir/icons/"
  cp "$SCRIPT_DIR/icons/boq-icon-dark.png" "$ext_dir/icons/"
}

# Cursor keeps the first registered grammar for a scope. An older
# bosley.boq-language install still owns source.boq, so refresh that
# folder if the editor is still pointing at it.
refresh_legacy_extension() {
  local extensions_root="$1"
  local registry="$extensions_root/extensions.json"
  local legacy_dir=""

  if [ -f "$registry" ]; then
    legacy_dir="$(python3 - "$registry" "$extensions_root" <<'PY'
import json, os, sys
registry, root = sys.argv[1], sys.argv[2]
try:
    data = json.load(open(registry))
except Exception:
    sys.exit(0)
for entry in data:
    ident = (entry.get("identifier") or {}).get("id", "")
    rel = entry.get("relativeLocation") or ""
    if ident == "bosley.boq-language" or rel.startswith("bosley.boq-language"):
        print(os.path.join(root, rel or "bosley.boq-language-0.0.1"))
        break
PY
)"
  fi

  if [ -z "$legacy_dir" ]; then
    for candidate in "$extensions_root"/bosley.boq-language*; do
      if [ -e "$candidate" ]; then
        legacy_dir="$candidate"
        break
      fi
    done
  fi

  if [ -n "$legacy_dir" ]; then
    echo "Refreshing previous Boq extension at $legacy_dir"
    copy_extension_files "$legacy_dir"
    python3 - "$legacy_dir/package.json" <<'PY'
import json, sys
path = sys.argv[1]
data = json.load(open(path))
data["name"] = "boq-language"
data["publisher"] = "bosley"
json.dump(data, open(path, "w"), indent=2)
open(path, "a").write("\n")
PY
  fi
}

install_extension() {
  local editor_name="$1"
  local extensions_root="$2"
  local ext_dir="$extensions_root/boq-lang"

  echo "Installing ${editor_name} extension..."

  copy_extension_files "$ext_dir"
  refresh_legacy_extension "$extensions_root"

  echo "✓ ${editor_name} extension installed to $ext_dir"
  echo "  Restart ${editor_name} to activate the extension"
}

install_vscode() {
  install_extension "VSCode" "$HOME/.vscode/extensions"
}

install_cursor() {
  install_extension "Cursor" "$HOME/.cursor/extensions"
}

if [ $# -eq 0 ]; then
  show_usage
fi

INSTALLED_ANY=false

while [ $# -gt 0 ]; do
  case "$1" in
    --vscode)
      install_vscode
      INSTALLED_ANY=true
      ;;
    --cursor)
      install_cursor
      INSTALLED_ANY=true
      ;;
    --help|-h)
      show_usage
      ;;
    *)
      echo "Error: Unknown option '$1'"
      show_usage
      ;;
  esac
  shift
done

if [ "$INSTALLED_ANY" = true ]; then
  echo ""
  echo "Installation complete!"
fi
