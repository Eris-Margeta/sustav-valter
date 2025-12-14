# AI DEVELOPMENT GUIDE & PROTOCOLS

**PROJECT:** System VALTER
**TARGET AUDIENCE:** AI Assistants / LLMs
**LANGUAGE:** English (Technical Specifications)

---

## 1. THE `DCTX` CONTEXT PROTOCOL (CRITICAL)

The user provides project context using a custom utility called `dctx` (Directory Context). This utility wraps file contents in specific XML-like tags and ID markers (e.g., `<FILE_CONTENT_START ID="F009">`).

### 🛑 THE PROBLEM
AI models often confuse the **Input Format** (what they read) with the **Output Format** (what they should write).
*   **DO NOT** wrap your code responses in `[DIRCONTXT_LLM_SNAPSHOT]`, `<FILE_CONTENT_START>`, or `<DIRECTORY_TREE>` tags.
*   **DO NOT** include the file ID markers (e.g., `ID:F009`) in your response.

### ✅ THE SOLUTION
When asked to provide code, simply provide the **filename** (path) and the **code block**. Nothing else.

**Correct Format:**
> **File:** `internal/monitor/monitor.go`
> ```go
> package monitor
> ... (full code) ...
> ```

---

## 2. FILE DELIVERY WORKFLOW

The user (Director) prefers a strict, atomic workflow to prevent errors and token overload.

1.  **ONE FILE AT A TIME:** Never dump 5 files in a single message.
2.  **WAIT FOR CONFIRMATION:** Send one file, then wait for the user to say "next" or "dalje".
3.  **FULL CONTENT ONLY:** Never use placeholders like `// ... rest of the code ...` or `// existing code`. Always output the **entire, compilable file** from package declaration to the last bracket.
4.  **NO WRAPPERS:** Do not wrap the file in metadata tags intended for the `dctx` parser.

---

## 3. DOCUMENTATION MAINTENANCE

Writing code is only 50% of the job. The system relies on strict bureaucracy.
After any significant feature implementation or architectural change, you **MUST** update the following files:

1.  **`zadatci.md` (Tasks):**
    *   Mark completed tasks with `[x]`.
    *   Add new tasks for discovered bugs or next phases.
2.  **`DNEVNIK-PROMJENA.md` (Changelog):**
    *   Log changes under the correct version.
    *   Use the "Keep a Changelog" format.
3.  **`README.md`:**
    *   Update installation instructions, commands, or architecture descriptions if they changed.

---

## 4. SYSTEM PHILOSOPHY (VALTER)

*   **Manual First, Auto Later:** Do not build complex automation before the manual process is verified via the file system.
*   **H-A-H Communication:** Humans and Agents communicate via `.md` files, not direct chat interfaces.
*   **Always-On:** The system is designed as a Daemon (`valter aktiviraj`), not a CLI tool.
*   **Yugoslav aesthetic:** The tone should be bureaucratic, precise, and industrial (80s style).

---

**APPROVED BY:**
Eris Margeta, Lead Architect
