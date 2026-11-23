# AzerothCore server

The live server: where it runs, how to reach it, what's installed. For table and DBC layouts, see
[azerothcore-data.md](azerothcore-data.md).

## Source and containers

- [ac] is what runs: `azerothcore-wotlk-pb`, branch `Custom`, origin ArkosLUL/azerothcore-wotlk.
  `G:\DevStuff\GitHub\azerothcore-wotlk` (a mod-playerbots fork) is **not** the live server.
- [ac]'s `AGENTS.md` governs work there:
  - don't build or configure unless asked
  - SQL changes only go in `data/sql/updates/pending_db_*`
  - plans go in `.agents/plans/`
  - credit upstream authors
- Auditing an upstream merge into [ac]: `git log --no-merges <old>..<merge>` misses what the merge commit itself
  adds, such as `data/sql/updates/pending_db_world/` files. Diff the merge against its second parent
  (`git diff <merge>^2 <merge>`) or list those files too.
- Containers, from [ac]'s docker compose:

  | Container | Details |
  |---|---|
  | `ac-database` | mysql 8.4 on `127.0.0.1:3306`, stock `root`/`password`; DBs `acore_world`, `acore_characters`, `acore_auth`, `acore_playerbots` |
  | `ac-worldserver` | :8085; SOAP on 7878 (`configurationOverrides/Soap.env`) |
  | `ac-authserver` | :3724 |
  | `ac-db-import`, `ac-client-data-init` | one-shot |

  - Network: `azerothcore-wotlk-pb_ac-network`.
  - mod-chronicle's app runs alongside, as `chronicle-app-1` on :4000.
- There's no mysql CLI on the host. Query with
  `MSYS_NO_PATHCONV=1 docker exec ac-database mysql -uroot -ppassword -N -e "…"`, and name the database
  in each query.
- Rebuild, only with the user's OK: `cd [ac] && docker compose build ac-db-import ac-worldserver &&
  docker compose up -d`. It's ready when "World Initialized" appears in `docker logs ac-worldserver`.
  Build both: `ac-db-import` applies module SQL to the auth, characters and world DBs, and a worldserver missing a
  module's table crash-loops. The worldserver itself applies mod-playerbots' `acore_playerbots` SQL at startup. Both
  read `[ac]/modules` live, so a plain `up -d` or worldserver restart applies changed module SQL: check the modules'
  working trees for unfinished edits before any restart. Module C++ goes live only with a worldserver rebuild,
  which compiles the module working trees as they stand, uncommitted edits included.
- To compile-check C++ without a rebuild, use image `acore/ac-wotlk-build:master`: mount [ac]'s `src/` over its
  `/azerothcore/src` and run a module file's command from its `/azerothcore/build/compile_commands.json` with
  `-fsyntax-only`. mod-bis-tooltip's `test/syntax-check.sh` does this. A module file that
  `compile_commands.json` lacks compiles with any other module file's flags.
- `/acoreReforge` needs the worldserver's SOAP, an administrator login: publish 7878 only on
  `192.168.49.35` and `127.0.0.1`, never `0.0.0.0`: `DOCKER_SOAP_EXTERNAL_PORT=192.168.49.35:7878` in
  `[ac]/.env`, plus a `127.0.0.1:7878:7878` port and `Soap.env`'s `env_file` line in
  `[ac]/docker-compose.override.yml` (all gitignored). Sim containers reach it at `http://192.168.49.35:7878/`;
  without a login, SOAP answers a 401 fault. If `192.168.49.35` isn't up when Docker starts the worldserver,
  Docker may refuse to start it.
- mod-reforging's `RemoveReforge` then `Reforge` (NPC, bots) rely on `CharacterDatabase.WorkerThreads = 1` (live):
  with more workers the async DELETE can land after the INSERT, and the reforge is gone after a restart.
  `.reforge apply` writes synchronously and doesn't.
- Character data reaches the DB only when a character saves. Before reading it, ask the user to run
  `saveall` in the worldserver console. Agents have no SOAP login (only `prod.env` holds it), and don't
  `docker attach`.

## DBCs

- The live copies are at `ac-worldserver:/azerothcore/env/dist/data/dbc/`, and in volume
  `azerothcore-wotlk-pb_ac-client-data`: mount it `:ro` and read `<mount>/dbc`. Windows can't browse
  the volume.
- Copy files out with `MSYS_NO_PATHCONV=1 docker cp ac-worldserver:/azerothcore/env/dist/data/dbc/<file> <dir>`.
- `A:\WOW\dbc\Clean` holds stock 3.3.5a; `A:\WOW\dbc\Changed` holds the user's edited client. The gt*.dbc
  files match across all three copies. `A:\WOW\dbc\Server` isn't the live copy (its Spell.dbc differs), so
  copy DBCs out of the container when they must match the server.

## Config

- `[ac]/configurationOverrides/*.env` sets `AC_*` vars, which override keys in
  `[ac]/env/dist/etc/**/*.conf` (e.g. `modules/mod_reforging.conf`).
  - Only a module's `.conf` is read, never its `.conf.dist`. The container copies each conf.dist there
    once, never updates it, and creates no module `.conf`: a module without one (mod-sim-validation)
    runs on its code defaults plus `AC_*` vars. A `.conf` you write by hand is read but lives outside
    git, so rebuilding `env/dist/` loses it (mod-bis-tooltip has one). The installed
    `spell_tweaks.conf` is an old copy with 10 of its conf.dist's 19 keys, so the other nine switches run
    on their code defaults (on).
  - Env names follow `IniKeyToEnvVarKey`, with quirks: `StatModifierRaid25M` → `RAID_25_M`,
    `Raid10MHeroic` → `RAID_10_MHEROIC`, `DKGhoul` → `DKGHOUL`.
  - `MapUpdateInterval` is 100 ms live (`ServerPerformance.env`; conf.dist says 10).
  - `tools/acore/gen_server_defaults` turns the live config into the sim's defaults.
- Live config changes need the user's OK.

## Modules that affect the sim

| Module | On the server | In the sim |
|---|---|---|
| mod-individual-progression | Gates content by [progression tier](#progression-tiers). Its `data/sql/world/base/{tbc,vanilla}_item_changes.sql` is applied (438 TBC-era items at pre-3.0 stats). Its `optional/` SQL isn't. It has a damage penalty below tier 13 | items come from the server DB ([ADR 0002](../adr/0002-item-data-from-live-db.md)); item availability per tier from the server catalog ([ADR 0005](../adr/0005-server-item-catalog.md)); the penalty is ignored |
| mod-reforging | moves 40% of one stat into another; stats 6, 13, 14, 31, 32, 36, 37; never into a stat the item already has. Reads `character_reforging` only at startup. `.reforge apply <character> <slot>:<item>:<from>:<to> …` (administrator, console and SOAP) sets or removes (`0:0`) equipped items' reforges, live for an online character, in `character_reforging` for an offline one. Every reforge change logs at Info under `module.reforging` (`docker logs ac-worldserver`, `Server.log`): character, item, stats and source (the reforger NPC, item destroyed, item moved off the character, "another module" = playerbots), plus each `.reforge apply` reply line | `ItemSpec.reforge`; the Caps tab's [Apply on server](stat-caps.md#apply-on-server) calls the command |
| mod-racial-trait-swap | swaps racial abilities, not base stats or faction | `Player.racial_traits` |
| mod-shared-professions | shares profession skills and spells per account, applied at login | any number of professions |
| mod-dungeon-scale | raid creature stat multipliers; live boss health ×1.2 | server setting ([ADR 0004](../adr/0004-server-config-as-settings.md)), applied to targets ([server-parity](server-parity.md#other-measured-server-behaviour)) |
| mod-spell-tweaks | spell, talent and item-effect changes, listed in the parity INVESTIGATION; swaps two hunter talent tiers | toggles become server settings; talents keep stock tree positions |
| mod-playerbots | bots fill the raid; strategies in `acore_playerbots.playerbots_db_store` | none |
| mod-chronicle | combat logs, inside instances only. The server deletes its copy after upload, so download from the app API | recorded runs |
| mod-sim-validation | ours, and its own git repo. `.simval` GM commands, test dummies 999000–999008 (mod-dungeon-scale's `DisabledID`, so never scaled), output in `[ac]/env/dist/logs/simval/`. `Enable = 0` by default; `configurationOverrides/SimValidation.env` turns it on live. Every `.simval` command refuses while it's off | validation ([server-validation.md](server-validation.md)) |
| mod-bis-tooltip | ours, and its own git repo. Serves the BiS dataset in `acore_world.bistooltip_*` to the BisTooltipAC addon over addon whispers; `.bistooltip` commands. Wire format, config and tests: its `README.md` | nothing; it ships what `acbis` exports ([acbis README](../../tools/database/acbis/README.md)) |
| mod-npc-enchanter | NPC 601015 applies nearly every WotLK enchant free, at any tier. Profession enchants check skill == 450; Hyperspeed Accelerators checks Engineering == 400, so a 450 engineer can't buy it there | enchants count as available in every phase |

The other installed modules (transmog, token-turnin, mount-scaling, …) only touch a few items.

## Progression tiers

mod-individual-progression stores a character's tier as rewarded quest `66000 + tier`.

| Tier | Opens | Reached by killing |
|---|---|---|
| 13 | Northrend, its 5-mans, Naxx 533, OS 615, EoE 616 | – |
| 14 | Ulduar 603 | Kel'Thuzad |
| 15 | ToC 649, ToC5 650 | Yogg-Saron |
| 16 | ICC 631 and FoS 632, which gates PoS 658 and HoR 668 | Anub'arak |
| 17 | RS 724 | the Lich King |

- Map gates: `IndividualProgressionPlayer.cpp`. VoA phases its bosses in (`IndividualProgression.cpp`):
  Archavon 13, Emalon 14, Koralon 15, Toravon 16. Argent Tournament spawns carry `phaseMask` 65536 and
  phase in at 15 (`checkIPPhasing`).
- Bug: level-80 Onyxia (249) has no tier gate, so any level-80 character enters. The user counts her as
  tier 15, which is what the BiS catalog does.
- Vendors:
  - `IndividualProgressionAwareness.cpp` hides emblem vendors below their tier: 33963/33964 below 14,
    35494/35495/35573/35574 below 15, 37941/37942/38858 below 16.
  - `conditions` type 23 rows needing quest `66000 + N` gate single vendor items at tier N. Harold Winston
    (32172) sells the epic gems at 15. `wotlk_vendors.sql` gates Timothy Jones' Jewelcrafting designs (the
    epic cuts, Nightmare Tear) the same way, at 15.
- Emblems (`data/sql/world/base/wotlk_emblems.sql`): Heroism and Valor 13, Conquest 14, Triumph 15, Frost 16.
  A few trickle in earlier (Sartharion's Satchel of Spoils holds a Triumph at 13, and Usuri Brightcoin trades
  Triumph down); the catalog keeps these tiers as floors.
- Uncut epic gems also drop from Titanium Ore prospecting (reference 13005) with no tier condition, so
  they're obtainable at 13. The cuts wait for Timothy Jones' designs at 15.

## Raid characters

- The raid group is led by Deathsong: 25 raiders in subgroups 0–4. It's disbanded and remade often.
- The user plays only Deathsong. Every other raider is a playerbot, including Agony, Felesta and
  Nightwarrior, which the user used to play (accounts 515 = Felesta, 516 = Deathsong and the other two).
- Every raider holds all 11 primary professions and has Toughness r6 and Master of Anatomy r6. Skill
  values don't show who has a bonus ([azerothcore-data.md](azerothcore-data.md#professions)).
- Herbalism in an export doesn't mean the raider knows Lifeblood (55503): only some do. The sim still
  gives every herbalist Lifeblood. Either the user `.learn`s it, or the difference is accepted.

## Server-dev gotchas

- `PSendSysMessage` prints nothing to a console session. Use `SendSysMessage` + `SetSentErrorMessage`.
- Relog after `.maxskill`, or crit isn't recomputed.
- Characters leveled by GM command never learn trainer spells, Parry (3127) included: `.learn` them.
- `.learn` fails with the dummy selected. A GM's guardian (the Fire Elemental) never attacks: `.gm off`.
- A triggered `.cast` never summons a totem: cast it from the client (a raw `CMSG_CAST_SPELL`).
- The e2e client never sees passive auras, so `HasAura` on one is always false.
- `.cast <id> triggered` runs no spell effect (`TRIGGERED_FULL_DEBUG_MASK` holds `TRIGGERED_IGNORE_EFFECTS`), so
  it deals and summons nothing: cast untriggered for a spell's effects. The aura's effects and a form's passives
  go on at its next map update, about 500 ms later. Wait before recording.
- Form, stance and presence bonuses and improved raid buffs take a newly learned talent only on a new cast.
- `.learn` never fills `m_talents`, so a `Player::HasTalent` check fails for a talent learned that way:
  a character (or recorded-run bot) given its talents by `.learn` misses every talent-gated server effect.
- mod-individual-progression refuses death knights (`CHAR_CREATE_DISABLED`) until a character on the
  account reaches progression tier 12: `.ip set <name> 12` one and log it out first.
- `.additem <id> -1` destroys the item even when it's equipped. `.additem A B` reads A as a character guid
  only when one has that guid and B is an item entry too, giving that character item B; otherwise it gives
  item A, count B (`MultiConsumer<Optional>` in `ChatCommand.h`). Name the player first (the e2e's
  `runner.addItem`). It only fills the bags: gear a test must wear goes on with `.simval equip`.
- The playerbot factory resets a bot's progression, and below `PROGRESSION_PRE_TBC` the live
  `VanillaPowerAdjustment` scales a level 80's damage by 0.3. A recorded run sets `.ip set <name> 18` after
  gearing.
- Character deletes commit asynchronously, so poll for them. `CharacterCache` refuses a delete from
  another account.
- AzerothGhost, the e2e client, needs the Warden OS FourCC patch, plus `E2E_WORLD_ADDR` because the
  realmlist gives the public address.
- GM command loops freeze the world thread, so cap their iterations (simval's `MaxIterations`).
- Maps update on worker threads (`MapUpdate.Threads` is above 0 live), so a module hook called from a map's
  update runs on one (`OnSpellSendSpellGo`). An object's removal runs on the world thread once the maps are done
  (`Map::DelayedUpdate`: `OnCreatureRemoveWorld`), at the same `GameTime`. Lock what hooks share
  (`SimValidation::AppendLine` does).
- A bot relogging right after a level-up can crash the worldserver: core's `ServerMailReward::OnPlayerLogin` query
  callback runs on a null player. Docker restarts it, disconnecting everyone online.
