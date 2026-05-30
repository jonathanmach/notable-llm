---
name: import-ace-study-guide
description: Extract chapter Review Questions (with answers + explanations) from the Google Cloud Associate Cloud Engineer study-guide markdown in /mnt/storage/temporary and import them into the quiz app as an ACE data source. Use when asked to import/extract questions from the ACE study guide, that .md file, or a specific chapter of it.
---

# Import ACE Study Guide questions

Extracts multiple-choice **Review Questions** from the *Google Cloud Associate
Cloud Engineer Study Guide* (Dan Sullivan), an OCR'd markdown file, and imports
them into the quiz app's "ACE" folder as a JSON data source.

## The data source

- **Location:** the single `.md` file in `/mnt/storage/temporary/`
  (currently `google_cloud_associate_cloud_engineer_study_guide.md`).
  Resolve it dynamically — don't hard-code the filename:
  ```bash
  ls /mnt/storage/temporary/*.md
  ```
- It is OCR output, so it has artifacts you MUST normalize (see Cleanup).
- Page boundaries appear as lines like `<!-- Page 79 -->`.

## Document structure

Each chapter ends with a **Review Questions** section, then the next chapter
begins. All answers live in a single **Appendix** at the end of the book.

### Finding a chapter's questions

The real section header is the line `Review Questions` **with no trailing page
number** (the entries with page numbers, e.g. `Review Questions 37`, are either
the table of contents at the top of the file or running page headers — skip
them). List candidates:

```bash
grep -n -E "^Review Questions$" FILE
```

The Nth such standalone header is Chapter N's review section (Ch1 ≈ line 1648,
Ch2 ≈ line 2515, …). Confirm by reading nearby chapter markers:

```bash
grep -n -E "^Chapter [0-9]+:" FILE   # body section intros
```

The questions section runs from the `Review Questions` header until the next
chapter's content begins (the next `Chapter` heading block / `THIS CHAPTER
COVERS` objectives). A chapter has 20 questions, numbered `1.`–`20.`.

### Question format

```
1. <stem, possibly wrapped over several lines>
A. <option, possibly wrapped>
B. ...
C. ...
D. ...           (some questions have E. / F.)
```

The first line after the header is `You can find the answers in the Appendix.` —
ignore it.

### Finding the answers (Appendix)

The appendix has one block per chapter, headed by `Chapter N: <Title>`
(e.g. `Chapter 2: Google Cloud Computing Services`). It appears late in the file
(after `Answers to Review Questions`). Locate the chapter's block:

```bash
grep -n -E "^Chapter [0-9]+:" FILE | awk -F: '$1 > 13000'   # appendix copies
```

Each answer looks like:

```
1. C. The correct answer is C. <explanation, wrapped over several lines>
```

The letter immediately after the question number is the correct option. The rest
is the explanation. Read it until the next `<num>.` answer begins.

## OCR cleanup (apply to every stem, option, and explanation)

OCR introduced consistent artifacts. Normalize them:

1. **Join wrapped lines.** Stems/options/explanations span multiple physical
   lines; collapse to a single space.
2. **Fix hyphenation/spacing.** OCR inserts a space around hyphens and splits
   words across line breaks:
   - `low- latency` → `low-latency`, `back- end` → `back-end`,
     `rate- limiting` → `rate-limiting`, `Text- to- Speech` → `Text-to-Speech`
   - word split across a line break like `computa-\ntionally` → `computationally`,
     `Com-\npute` → `Compute`, `preempt- ible` → `preemptible`
   - Use the clean form that reads as normal English.
3. **Question-number OCR slips.** Numbers are sometimes split, e.g. `1 7.` means
   question **17**. Match the number to its position in the 1–20 sequence.
4. **Strip running headers / page markers** that fall inside a section:
   `<!-- Page N -->`, `Review Questions 37`, `38 Chapter 2 ■ Google Cloud
   Computing Services`, `476 Appendix ■ Answers to Review Questions`.
5. Preserve the meaning exactly — fix only OCR noise, never reword the content.

## Output format

Write `data/ace_ch<N>.json` (project root `data/` dir) — a JSON array matching
the importer (`backend/services/importer.go`):

```json
[
  {
    "id": "ace-ch2-q1",
    "question": "<cleaned stem>",
    "options": ["<A>", "<B>", "<C>", "<D>"],
    "correct": 2,
    "explanation": "<cleaned appendix explanation>",
    "topic": "<short topic>"
  }
]
```

- `id`: `ace-ch<N>-q<num>`.
- `correct`: **0-indexed** into `options` (A=0, B=1, C=2, D=3, …). Convert the
  appendix letter.
- `options`: in A,B,C,D… order, label letters dropped (importer re-labels).
- `topic`: a short topic for filtering/weak-topic analytics. Derive a concise
  label from the question's subject (e.g. "Load Balancing", "Containers",
  "Databases", "Serverless", "Observability"). Keep them reasonably consistent
  across the chapter.
- Verify the array has all 20 questions and every `correct` index is valid.

## Importing

The "ACE" folder is `folder_id 1` (confirm via `GET /api/folders`). The backend
runs on `:8090`.

**Path gotcha:** the backend runs in Docker with the project's `./data` dir
mounted at `/data` (see `docker-compose.yml`). So `file_path` must be the
**in-container** path `/data/ace_ch<N>.json`, NOT the host path — the host path
returns "cannot open file". (If the backend is instead running via local
`go run` from `backend/`, use the host absolute path.)

```bash
curl -s -X POST http://localhost:8090/api/folders/1/datasources/import \
  -H 'Content-Type: application/json' \
  -d '{"name":"ACE Study Guide — Chapter <N>","description":"<chapter title> (Dan Sullivan, 2nd Ed.)","file_path":"/data/ace_ch<N>.json"}'
```

First check `GET /api/folders/1/datasources` to avoid importing the same chapter
twice. After importing, the response includes `question_count` — confirm it's 20.
