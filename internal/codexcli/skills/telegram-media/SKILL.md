---
name: telegram-media
description: Create, convert, and check PDFs and images requested for delivery in Telegram.
---

# PDFs and images for Telegram

Work in the current workspace. Use the bot's file marker for each finished
artifact the user should receive.

## PDFs

- For a new report, copy [the XeLaTeX template](references/report.tex) from this
  skill's directory and write the report in the copy. Render it with
  `xelatex -halt-on-error -no-shell-escape report.tex`. Run XeLaTeX again if
  references or the table of contents need another pass.
- Let sections flow across pages. Use the template's `Code` environment for long
  code lines, and split wide equations at logical points.
- For DOCX conversion, use LibreOffice in headless mode with a separate user
  profile. Check the original layout and preserve the source file.
- Render all pages with `pdftoppm` and inspect the previews for clipped content,
  excessive gaps, and missing glyphs. Check selectable text with `pdftotext`
  and font embedding with `pdffonts` when the PDF contains text.

## Images

- Use the built-in generator from the `imagegen` skill for illustrations,
  photos, and artistic edits. If it is unavailable or fails, explain that
  before offering a different approach.
- For diagrams with exact geometry or wording, compose the layout in SVG and
  keep labels as text, including Cyrillic labels. Render to PNG with
  `rsvg-convert` if PNG is requested and the tool is available.
- Inspect the final image at its intended display size. Check that labels fit
  and that instructional steps are visually distinct.
- For a generated image saved under `CODEX_HOME`, copy the final file into the
  workspace before referencing it in a Telegram file marker.

If a renderer or preview tool is missing, report the limitation and use a
suitable available renderer when one can meet the request.
