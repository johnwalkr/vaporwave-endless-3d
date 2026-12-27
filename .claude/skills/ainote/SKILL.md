---
name: ainote
description: Use when the user says "make an AInote", "AInote this", or asks for a note in AInotes. Also use after committing in a project, when the standing rule or the commit hook says to update the note. Creates or appends the current project's note in their AInotes folder, then commits and pushes it.
---

# AInote

The user keeps one markdown note per project in a folder called AInotes. Each note is a detailed summary of what they asked for, what was done, and what was committed and pushed. When they say "make an AInote" (or "AInote this", "add this to AInotes", "make a note in AInotes"), write the note for the project you are working on in this conversation, then commit and push it. Do not ask for confirmation first; ask only if the project name is unclear.

## Where the notes live

- Folder: `../AInotes`, the folder called `AInotes` next to the project folder. When the project is inside a folder, such as `windows-utilities/fanmon`, it is one level further up: `../../AInotes`. Use the one that exists.
- It is a git repository. Remote `origin` is a private repo, branch `main`.
- `README.md` in that folder states the rules. Read it first; if it disagrees with this skill, follow the README.

The AInotes folder is usually NOT the folder you are working in. All of the user's projects live in one folder, some of them grouped in folders inside it, and `AInotes` is directly in that one folder. When you are not in a project folder, it is in the folder that holds all the user's projects. Never create an `AInotes` folder inside the project, and don't search Google Drive or other places for it. The project you are working on lives elsewhere; the note about it goes in AInotes.

## Steps

1. **Reach the folder.**
   - Running on the user's own computer (VS Code, a terminal): use the folder above directly.
   - Running in a cloud session linked to their PC: use the device shell, where the folder is mounted at `$HOME/mnt/AInotes`. If it is not connected, request access to the `AInotes` folder next to the project folder.
   - Running in an online session (a claude.ai project thread) with GitHub access: attach the repository `AInotes` of the user's GitHub account with push access and work in a clone of it, instead of the folder on the PC. Run the scripts there. The PC gets the note with its next pull.
   - If you cannot reach it at all, say so and give the note text in the reply so nothing is lost.

2. **Work out the project name.** Use the name of the project in this conversation: the repo or workspace folder name, or the name the user uses for it. Write it in PascalCase with no spaces (`cm5-carrier` becomes `CM5Carrier`, "motor control" becomes `MotorControl`). If you cannot tell which project this is, ask one short question.

3. **Look for an existing note.** List the AInotes folder and look for `*_<ProjectName>.md`. Match loosely: ignore case, hyphens, underscores and spaces, so `cm5-carrier` finds `2026-11-15_CM5Carrier.md`. One project has exactly one file.

4. **No existing file: create it.** Name it `yyyy-mm-dd_<ProjectName>.md` using today's date in the user's timezone. Start it with:

   ```markdown
   # <ProjectName>

   Project folder: <where the project lives, and its repo if it has one>
   ```

   then add the first entry (step 6) and the summary (step 7).

5. **Existing file: append to it.** Add the new entry at the end of the file.
   - Never create a second file for the same project.
   - Do not rename the file or change the date in its name on your own. Rename it only when the user asks, for example to change the date or the project name: use `git mv` so the history carries over, keep the `yyyy-mm-dd_<ProjectName>.md` form, check nothing else in AInotes refers to the old name, and commit with "Rename <ProjectName> note".
   - Never rewrite, reorder or delete what is already there. The summary block at the bottom is the exception: the script in step 7 rewrites it.
   - Append with a real append operation (`>>`, or an edit that adds after the last line). Do not rebuild the file from text you read earlier; it may have been truncated.

6. **Write the entry.** Write a detailed summary, so the user can later remember what they did. It is a summary, not an archive: cover everything of substance since the last entry in the file, but do not reproduce chats or file contents. Use exactly these three sections:

   ```markdown
   ## yyyy-mm-dd

   Model: <the model you are, by name and ID, for example Claude Fable 5.2 (`claude-fable-5-2`)>

   ### What I asked
   - ...

   ### What we did
   - ...

   ### Committed and pushed
   - <short hash> <yyyy-mm-dd> <commit subject>
   ```

   - "Model:" line: directly under the date heading, name the model or models that did the work in this entry, with the model ID. If you switched models or used subagents on another model, list each. Do not guess: if you do not know which model earlier work used, name only the ones you know.
   - "What I asked": the user's requests, in order, one line each, with enough detail that each request makes sense on its own (what they wanted, and why if they said).
   - "What we did": what was built, changed or decided, and what the user did themselves. Be specific: name the files, parts, tools and settings involved, the approach taken, and anything that was tried and dropped. Several lines per topic is fine.
   - "Committed and pushed": one line for every commit in the project's repository since the last entry, oldest first. Get them with `git log --reverse --date=short --format="- %h %ad %s"`.
     - Start after the last hash listed in the note's previous commit list (`git log <last hash>..HEAD`). If the note has no commit list yet, or this is the first entry, list every commit in the history.
     - Every commit gets its own line, whoever made it. Never skip, merge or summarise commits.
     - End the section with one line on the state of the repository: `All pushed.`, or `Not pushed yet: <n> commits.`, or `Uncommitted changes: <files or folders>.` Check with `git status -sb` and `git log origin/<branch>..HEAD`.
     - Commit and push the project's own pending work first only if the user asked for that; otherwise report what is there.
     - If the project is not a git repository, write `- not a git repository`. If there are no new commits, write `- none`.
   - Todos and issues: the user's todos are GitHub issues in the project's repository. In "What we did", add one line for every issue that was added, started, closed, reopened or otherwise changed since the last entry, with its number, title and what happened to it, for example `Todo #4 "Add dark mode": closed as done`. Find them with `gh issue list --repo <owner/repo> --state all --search "updated:>=<date of the last entry>" --json number,title,state,stateReason,updatedAt`, together with what happened in this conversation. If nothing changed, or the project has no GitHub repository, leave the lines out.
   - Where to look, best effort: this conversation, the project's `git log` and `git status`, and Claude Code's saved chats for the project if they are easy to read (`~/.claude/projects/<folder>/*.jsonl`, where `<folder>` is the project path with `:`, `\` and `/` replaced by `-`). Do not hunt for history that is not there. If earlier chats are missing, for example because the project folder was moved, summarise from the files and commits and carry on.
   - No other sections. Do not add "other information", open questions or lists of what is still to do unless the user asks. Changes to todos and issues go in "What we did", as above.
   - If an entry for today already exists, add another `## yyyy-mm-dd` heading with the time, for example `## 2026-11-29 (15:40)`.
   - Do not put passwords, tokens or keys in a note.

7. **Update the summary at the bottom of the note.** Every note ends with a summary block between the lines `<!-- usage-summary:start ... -->` and `<!-- usage-summary:end -->`. It lists the models used and the totals to date: tokens, what those tokens would cost a company at current API list prices, kWh, GB, what that energy would cost in Luxembourg, and worst-case CO2, with that CO2 compared to km driven in a 2017 Ford Focus RS (the user's car), km by train in Europe and km by short-haul flight in Europe (one person). Never write or edit it by hand. After adding the entry, run from the AInotes folder:

   ```
   py -3 app/usage.py <the note file>          (Windows)
   python3 app/usage.py <the note file>        (Mac or Linux)
   ```

   - The script counts the tokens in the Claude Code sessions saved for the project on this computer, adds them to `usage/<ProjectName>.json`, and rewrites the block so it is the last thing in the file. It finds and moves the block itself, so add your entry at the end of the file as usual, even though that puts it after the old block.
   - The same run rewrites the tables of all projects (all usage, and since the first day of this month) in the `## Summary` section of the AInotes `README.md`, below the screenshot (every project's tokens, cost, worst-case CO2 and how far that CO2 would take a Ford Focus RS, a train passenger and a flight passenger, and the date of the run). Never edit that table by hand either.
   - **In an online session** (a claude.ai project thread or cloud session) nothing is saved on a computer, so hand the script the session's own totals. Get them with the `get_session` tool of claude-code-remote: once without an ID for this session, and once with this session's `parent_session_id` for the project's main chat, if it has one. The totals are in `external_metadata.usage`; the model is `external_metadata.last_served_model`. Never estimate them and never add them up from messages. Write them to a file outside the AInotes folder, with today's date in the user's timezone:

     ```json
     [{"session": "session_...", "model": "claude-opus-5-6", "day": "yyyy-mm-dd",
       "usage": {"input_tokens": 0, "output_tokens": 0, "cache_read_tokens": 0, "cache_write_tokens": 0}}]
     ```

     then run this in place of the command above. It records them and updates the block:

     ```
     python3 app/usage.py --online <the note file> <that file>
     ```

     - The totals run from the start of the session, so record them again at every note: only the increase is added, and it counts for the day given. Tokens used after the last note of a session are not counted.
     - If the figures cannot be read, or the script refuses them, record nothing and say so in your report.
     - In a clone the script leaves the README's tables alone, because the project folders are not there. The next run on the PC includes these tokens in them.
   - The block is the one part of a note that is rewritten. It has one set of numbers; do not add a second summary or keep old totals.
   - If the script cannot run (no Python, the online totals cannot be read, the sessions folder is not reachable), leave the existing block as it is and say so in your report.

8. **Commit and push, without being asked.** In the AInotes folder:

   ```
   git pull --ff-only origin main
   git add <the note file> usage/<ProjectName>.json README.md
   git commit -m "Add <ProjectName> note" -- <the note file> usage/<ProjectName>.json README.md
                                               (or "Update <ProjectName> note")
   git push origin main
   ```

   - Commit only the note file you touched, its `usage/<ProjectName>.json` (if the script wrote one) and `README.md` (the script rewrites its table of all projects). If the folder has other uncommitted changes, leave them and mention them.
   - In a cloud session the device shell has no GitHub credentials and git cannot remove its lock files until the user allows deletion in the folder. Request delete permission for the AInotes folder, commit there, then relay the push through a clone you can push from (bundle the new commits across, push, and set `refs/remotes/origin/main` in the folder to the pushed commit).
   - **Another session may be saving a note in this folder at the same moment.** All sessions on a computer share the one AInotes folder, so expect it and work around it:
     - Name your files after `--` in the commit command, as shown. The commit then holds those files only, even when another session has added files of its own in between. Never use `git commit -a` or `git add -A` here.
     - If the pull stops because the folder has uncommitted changes that are not yours ("cannot fast-forward your working tree", "would be overwritten"), they belong to the other session. Do not stash, reset or commit them. Wait about ten seconds and pull again, up to three times. If it still stops, go on without the pull.
     - If a git command fails on a lock ("cannot lock ref", "index.lock", "another git process"), wait about ten seconds and run the same command again, up to three times. Never delete a lock file.
     - If the push is refused because GitHub has commits you do not have, pull and push again, up to three times.
     - If `README.md` shows changes you did not expect, the other session's run of the script rewrote the table. That is fine: commit it as it is. The table is rebuilt in full on every run.
     - Say in your report if you had to wait or retry.
   - If the push still cannot be done, leave the commit in place and tell the user the push is pending.

9. **Report in two or three lines:** which file, whether it was created or appended to, and whether the push went through.

## Keep every copy of this skill the same

The copy in AInotes (`skill/ainote/`) is the master. Change the skill there, never in a project and never in `~/.claude`. There are copies in `~/.claude/skills/ainote` on each computer and in `<project>/.claude/skills/ainote` in every project, so "make an AInote" works wherever a project is opened. One script keeps them all the same as the master. Run it from the AInotes folder:

```
py -3 app/sync_skill.py          (Windows)
python3 app/sync_skill.py        (Mac or Linux)
```

- It replaces every copy that differs from the master and gives a copy to a project that has none. Where a project keeps its copy in git, it commits that folder only, leaving any other work in the project alone, and pushes. Where the copy is not in git, it is updated and left as it is.
- Run it every time you make a note, after pushing the note, without being asked. It does nothing when the copies are already the same.
- Run it in the same turn whenever you change the master, after committing and pushing the change in AInotes.
- Never copy the skill by hand, and never edit a copy.
- Its commits in other projects need no note of their own. Each one is listed in that project's next entry like any other commit.
- If it reports that the claude.ai upload is out of date, tell the user. That copy cannot be changed from here; they upload `skill/ainote/SKILL.md` again on claude.ai.
- `py -3 app/sync_skill.py --check` only reports and changes nothing.
- Mention in your report what it changed, or that something could not be committed or pushed. If the script cannot run (no Python, a cloud session), say so and leave the copies as they are.
