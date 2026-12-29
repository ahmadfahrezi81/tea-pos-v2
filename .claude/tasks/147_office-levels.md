# Task 147 — Office levels: guest, member, admin

**Status: in the PR into staging of 2026-12-29, built 2026-12-24, tests pass; to check by hand (testing page 48, 49 and 63).**

## The goal

UAC decides what people reach on the screens, in the API and through the Assistant, so it has to be simple and tight. The owner, 2026-12-24: Finance and Tasks stop being separate, people get **member**, and **admin** is as strong as the owner in that app. Nobody has it for now: it is there for the day the owner hands the business to someone. Also closed here: today any admin can give themselves or anyone else more. [RFC: Simpler access, and what only the owner can do](https://app.notion.com/p/44095a71540581c88e85d72cb9106015).

## The levels

| | Guest | Member (new) | Admin and owner |
| --- | --- | --- | --- |
| See everything in the Office, Finance and Tasks included | yes | yes | yes |
| Finance: type spending, check a balance | | yes | yes |
| Tasks: make and change | | yes | yes |
| Fix a day or an order | | yes | yes |
| Supply, once it is built | sees | yes | yes |
| Pay: approve, reject, pay out, types and rates, the schedule | | | yes |
| Stores: add, change, delete | | | yes |
| People: let in, levels, stores, VIP, turn off, sign out | | | yes |

**One thing stays with the owner:** making someone an admin, in the Office or in chat, and changing or turning off someone who is one. Otherwise one admin could make ten.

Seller, Tea-Center and Chat keep their own levels as they are.

## The plan

1. **Migration:** the check constraint allows `backoffice` `member`. Backfill, safe to run twice: an Office guest who may change Finance or Tasks today becomes a member. The old `finance` and `tasks` rows stay until the release after this one, since the API that is still running reads them
2. **Go, levels (`internal/auth/access.go`):** `backoffice` offers guest, member and admin; `tasks` and `finance` go, and `auth.Area` with them
3. **Go, routes:** reads stay guest; Finance, Tasks and fixing days go down to member; Pay, Stores and People stay admin, as today
4. **Go, saving levels (`setPerson` in `handler/uac.go`, also used by `join.go`):** compare what is sent with what the person has now, and refuse with `owner_only` when someone else than the owner gives or takes away admin, or changes an admin. The page sends every level at once, so an unchanged one must pass. **What a person has now is their effective level** (`LevelIn`: with no level rows, `users.role` ADMIN is an Office admin), and `join.go`, which passes an empty person today, reads the rows someone may still have. **One shared check for every route that touches a person:** levels, name and phone (`setUacDetails` has no guard at all today), notifications off, sign out everywhere, end one session. The last three guard only the owner today, so an admin could still mute or sign out another admin
5. **`/me`:** keeps sending `finance` and `tasks` for one release, worked out from the Office level, for phones still on the old build. The same in `/uac`'s answers, and an old build's save, which still sends both, is accepted and they are ignored (without this it gets `bad_level`). For that one release a save also writes the old `finance` and `tasks` rows from the Office level, so going back to the version before takes nothing away from anyone
6. **Screens:** `useAccess()` without areas. Its `canWrite` is already true for a member, so Pay, Stores and People must ask for an admin instead, or a member sees buttons Go refuses. `AreaGate` and its lock go. Admin can be picked by the owner only
   **Both ways, by file:** fixing opens to a member (`store/fix/fix.ts` and `store/StoreOrders.tsx` ask for `admin` today); `HeaderActions` (`packages/shell/frame`) shows add and edit on `canWrite`, so the claim and commission types (`pay/settings/*/index.tsx`), Stores and People pass the level they need; `more/MoreRows.tsx` shows Settings to an admin only. Then every other `canWrite` in `apps/backoffice` is read once
   **The Apps page without the scrolling** (the owner, 2026-12-24): one row per app with its level, instead of every choice of every app (18 today). A tap opens the choices in a sheet: `PickInput`, as in Finance and Tasks, each level with its line (`sub`). The owner's example is Balance check's Pocket row (`finance/BalanceCheck.tsx`): an icon, the app's name small, its level under it (`rowIcon`, `label`). The rows live in `AppLevels` (`uac/PersonPage.tsx`), so Add person gets them too. One Save for all, as today

   ```txt
   ┌──────────────────────────────┐    ┌──────────────────────────────┐
   │ ← Apps                       │    │ Office                     ✕ │
   │ ┌──────────────────────────┐ │    │ None                       ○ │
   │ │ Seller                   │ │    │ Cannot open it               │
   │ │ Member                 > │ │    │ Guest                      ○ │
   │ │ Office                   │ │    │ Sees everything, changes     │
   │ │ Guest                  > │ │    │ nothing                      │
   │ │ Center                   │ │    │ Member                     ● │
   │ │ None                   > │ │    │ Types into Finance, Tasks    │
   │ │ Chat                     │ │    │ and Supply                   │
   │ │ VIP                    > │ │    │ Admin                      ○ │
   │ └──────────────────────────┘ │    │ Sees and changes everything  │
   │ [           Save           ] │    └──────────────────────────────┘
   └──────────────────────────────┘
   ```

7. **Counts and messages:** "waiting to be approved", with its badge and pushes, is only for who can approve
8. **The Assistant and MCP:** each tool's access follows its routes; the line in its instructions about Finance access goes
9. **Help and What's new,** in both languages
10. **Tests:** a guest, a member, an admin and the owner on one route of every kind; an admin making an admin, or changing one, also through letting someone in: refused; the owner doing it: saved; the backfill run twice; an old build's save. The permission test refuses every Office write that is not admin (`permission_test.go`): it gets the list of what a member may write instead

## Owner's part

- After the release, set the one other Office admin to member in UAC. By hand, not in the migration: it is a choice about one person

## Know before it ships

- **Every Office guest sees all of Finance** from then on. In production one guest does not have it today
- **In the old app (v1)** the other Office admin becomes a normal user as well, since saving a level also sets `users.role`. They also no longer get in while the app is closed for maintenance
- **While nobody is admin,** only the owner can approve, pay and let people in

## Done when

- The tests pass, and on staging a guest, a member, an admin and the owner each see and save what the table says

## Not in this task

- Opening the Assistant to everyone: its own task
- Handing the business itself to someone else (a new owner)
