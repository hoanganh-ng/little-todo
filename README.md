# little-todo

A tiny, text-only todo system that you control through Telegram.

This project provides a simple Telegram bot workflow for managing tasks without a separate UI or external storage: you interact with the bot in a chat, add tasks, mark them done, and get your current list and history — all via chat messages.

## Key ideas

- No separate UI or external database required.
- Interact via a Telegram bot inside a chat or group.
- The bot keeps a compact, pinned representation of current and completed tasks so you can fetch your list or history at any time.
- Current tasks list is limited to 50 items.
- History is capped at 150 completed tasks.

## Features

- Add a task (short text-only descriptions).
- Retrieve the list of current tasks.
- Mark a task done by replying to the task message.
- Retrieve task history with timestamps (when added / when completed).

## How to use

1. Create a Telegram bot (via @BotFather) and get its bot token.
2. Add the bot to the chat where you want to manage todos. (Group-chat usage and multi-user/group-specific features may be developed later.)
3. Pin the bot's status message (the bot will send and pin the status message itself to keep the task list).

Once the bot is in the chat, use the following commands in that chat:

- /add <task description>
	- Example: `/add Buy groceries`
	- The bot will post the new task as a message in the chat and include it in your current todo list.

- /list
	- The bot will show the current (not-done) tasks.

- /done (reply to a task message)
	- Reply to the specific task message you want to mark done and send `/done`.
	- The bot will mark the task as completed, update the pinned summary, and (optionally) show you the updated current list.

- /history [options]
	- Retrieve a compact history of completed tasks showing when they were added and when they were completed.
	- Supports optional date filtering (ISO dates, YYYY-MM-DD):
	  - `/history` — full history (up to the 150-item cap).
	  - `/history 2026-01-01` — show tasks completed on a specific date.
	  - `/history 2026-01-01..2026-01-15` — show tasks completed within a date range (inclusive).
	- Exact syntax may vary by implementation; the bot will aim for simple, human-friendly date parsing.

- /help
	- Show available commands and quick usage hints.

## Expected behaviour (user perspective)

- Adding a task posts a visible message for that task in the chat.
- Listing tasks returns the summarized list of current tasks.
- Marking done changes the task's state (the bot will edit or annotate it) and moves it to the completed history.

The bot aims to keep everything readable in the chat — messages are normal Telegram messages so you can scroll, search, and reply as usual.

## Privacy & storage

This is intentionally lightweight: tasks are stored via the bot's pinned message(s) in the chat, not in an external service. That means the chat owner/admins control visibility and retention. If you remove the pinned message or remove the bot, task metadata may be lost.

## Limitations

- Text-only tasks (short descriptions) — no attachments or rich content.
- Intended for small personal or small-group lists rather than large-scale task management.

## Contributing

Contributions, improvements, and bug fixes are welcome. If you'd like help adding features (filters, tags, commands), open an issue or submit a pull request.

## License

See the repository `LICENSE` file for licensing information.


