# Task 165 — The Assistant in a thread: thumbs, edits, and tagging who it answers

**Status: built 2026-12-30, checked on the local copy, waiting for the push to staging. The owner's feedback from trying it in VIP on staging with a second person.**

## The goal

Tagged in a VIP thread, the Assistant should be as easy to use, and to judge, as in its own chat.

## The plan

1. **Thumbs in a thread.** Under each answer, for the person it answered, the same thumbs up and down as in the private chat (one tap, the same tap takes it back). Everyone rates the answers to their own questions, so each answer has one vote. Answers already there get them too. No new table: the vote is on the turn, as today (`PUT /assistant/turns/{id}/rating`).
2. **Editing a message to tag it asks it.** Within the 15 minutes a message can be edited, adding @Assistant asks the question, once: a message it was already asked with is not asked again. It reads the thread as it is at the edit.
3. **It tags the person it answers.** With more than one person in the thread, the answer starts with a real tag (@Full Name), lit for them, written by Go and never by the model. Alone in a thread there is no tag: nobody else could be meant.
4. **Found in the same thread:**
    - it answered one person with the other's question, when both asked at almost the same time: it is now told whose message it answers, and that a colleague's question gets its own answer
    - an English question got its error message in Indonesian: the error now follows the question's language, and the app's only when that is unclear
5. **The chat follows an answer that arrives.** When an answer grew in just before a scroll event, the phone took it for the reader scrolling up and left the answer below the screen. Tried in the browser with that exact order: the old code lost it 4 times of 4, the new one never, and a reader who did scroll up is not moved.

## Done when

- Integration tests: the thumbs only for who asked, an edit that tags asks once, the tag with two people and not with one, the error's language
- The VIP evals pass on the real model
- Tried on staging after the deploy

## Not in this task

- Looking through many days of orders for a product ("orders with at least 2 melon"): today one day at a time
