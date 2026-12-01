# Changelog

## v1.2.38 — 2026-12-01

- Startup reports now show how long MiSTer had been on when the launcher started, when it saw the menu selection, and when MisterZine drew its first frame. Each entry also records whether a local network link and an IPv4 default route were available.
- If the screen stays on the MiSTer menu, the launcher records the last three distinct cores it observed. When a screen switch times out, it also checks which running programs have the active terminal or framebuffer open, or the framebuffer mapped. It gathers that information in the background while the launcher retries.

## v1.2.37 — 2026-12-01

- Read MiSTer’s newer v4 controller layouts, including saved button choices on Bluetooth pads. Existing v3 layouts still work.
- A second controller can browse through MiSTer while MisterZine reads an adapter directly. Changing controllers while holding a direction also releases it correctly. Thanks to Calle81 for reporting the DualSense and BlisSTer setup.
- Refresh the offline catalogue to the December 1 18:29 UTC export with 3,617 entries.

## v1.2.36 — 2026-11-30

- Opening MisterZine Arcade just after power-on could change the screen resolution and leave the MiSTer menu in control. The launcher now retries a temporary screen-switch failure and checks that MiSTer actually handed over the screen. An entry already selected at startup opens before the launcher warms its cache. Thanks to Malento for reporting this.
- Selecting another game or starting Update All during a screen-switch retry now cancels the old request. Selecting MisterZine again gives the new request its own turn.
- Refresh the offline catalogue to the November 30 18:24 UTC export with 3,586 entries.

## v1.2.35 — 2026-11-30

- A controller with working MiSTer controls can browse immediately, even with another adapter connected. A pad with incomplete controls offers setup on a button press. Moving a stick or D-pad alone can no longer interrupt browsing with setup. Thanks to Calle81 for reporting the BlisSTer case.
- Holding two buttons for **Not now** closes controller setup even if a third input comes and goes. That controller stays dismissed until you quit MisterZine. You can still set it up in **Options → Controls → Button mapping**.
- A controller that uses MiSTer’s button assignments can navigate alongside an adapter whose inputs MisterZine reads directly.
- Ben Weiss, bitfan2011, DaveTheDaring, Dennis Lam, Deth Slayer, Erik Markuz, ImperishableDani, Peter Bruemmer, Project Orb Weaver, Sergio Avila, Siccudrat, TaylorBat, Trans Witch Reviews and Warren Kabiling join the Patreon supporters in Credits.
- Refresh the offline catalogue to the November 30 export with 3,586 entries.

## v1.2.34 — 2026-11-16

- **Options → Data → ROM report** now shows the games with ROM problems instead of a "Rescan card" message. It clears the other filters and the search, sets **Filters → ROM check** to a problem in any version and returns to the list, with the number of games in the status bar. Favorites, Recents, genre and Neo Geo views give way to the first enabled view that shows the whole catalogue. While the background check is running, or when it found nothing to show, the row says so instead. `misterzine/rom_problems.txt` still lists the zip files to add or replace. Thanks to malento for asking what the row was for.
- In **Filters**, Y on a section heading turns every choice in that section back on, leaving the other sections and the search alone. The bottom bar offers **Y All on** only while something in the section is turned off, so a heading never empties the list. The rotation rule from Options stays in charge of **Rotation**, and with non-arcade cores hidden, **Type** keeps their saved choices. Thanks to malento for asking for a select-all.
- When the **Filters** bottom bar runs out of room, as on vertical screens, it now drops **B Back** before shortening **Y Only/all** to **Y Only**.
- The built-in source and core names include Rodimus Cores and the latest test builds, for cards that start without a connection. Earlier versions already learn them from the site.
- Credits: Andy Drake, Cathode Ray Jacob, Joao Pedro Kurtz, Lemur Themepark, lupin62, Mauro Guadagnini, ronalvel, Sanborn, Sophie McKeever and Wade Marshall join the Patreon supporters.
- Refresh the offline catalogue to the November 16 export with 3,171 entries.

## v1.2.33 — 2026-11-10

- **Found on card** keeps the previous game list and its launch choices available while a downloaded catalogue is checked against the card. The checked list appears with the selected game still highlighted if it remains visible. On a first scan, an empty card filter says **Checking card...**. Thanks to berp for reporting the cold-start case.
- Failed or incomplete card scans retry automatically, even offline, with increasing delays. When the previous list is kept, the failure notice explains that it is using previous results. Repeated identical failures stay quiet, and **Rescan card** retries immediately.
- Credits: Aaron de Zeeuw, Aidan Moher, andynumbers, Brandt Van Rees, Brendan McCoy, Brian M, Cameron Sander, Charles Soell, Daniel Acedo Calderon, djconcarne, Don Zauker, Doss, Douglas Denton, Eric Cannon, Fallon, FiveSide, Francisco Balugas, Georald Camposano, Getu, Guillermo Tunon, Hoby Brenner, indigotrance, IndyGotcha, jheggstrife, jklax, joeverdrive, Jon Applebaum, justserii, KholdFuzion, L, Lawrence Morrison, Lilja Vesa, Marcos Rubio, Mark Ozone, Michael Smalley, ndstudio, Nicholas Murray, PA_Marvin, Pat Blackwell, Pete Rittwage, Phi Long Tran, Rajah, Richard Kimmel, Roadside Explorers, Ross Grivell, Rudi, Rune P, ryretro, Samuel, segacollection, Tyler Moyer, Vinay Srinivasan, Yoshimitsu Ashikaga and Zubi Khan join the Patreon supporters.
- Refresh the offline catalogue to the November 10 export with 2,942 entries.

## v1.2.32 — 2026-11-09

- **Found on card** opens with the last complete scan's results, including when returning from a game. The list keeps the selected game while a background scan checks for additions and removals. On a DE10, returning from 1942 to a populated list took a median of 5.9 seconds, down from 7.4 seconds across three runs per build. All three returns landed on 1942. Thanks to berp for the report.
- Refresh the offline catalogue to the November 9 export with 2,940 entries.

## v1.2.31 — 2026-11-08

- MisterZine finds arcade collections with their own core folders, including Ongo Isolated. Run **Options → Data → Rescan card** after adding one. A game keeps its catalogue entry and favorites, and **Details** lets you choose between copies. Each copy launches with the core from its own collection. **Sources → in INI** also recognizes Ongo Isolated as Ongo. Thanks to segaman for reporting the missing games.
- **Filters** opens with your saved choices. Counts fill in for expanded sections after the page transition, and a source’s cores are sorted when you expand it. On a MiSTer Pi with a saved source filter, the median time from a button press to the first visible change fell from 727 ms to 74 ms.
- The button assigned to **View** no longer acts as a second **OK** in **Options** or **Available views**. It still switches between one choice and all choices in **Filters**. Thanks to PhiLongTran for reporting the extra button action.
- **Favorites A-Z** and all 15 genre views show the original release year beside each title when known. **Recents** still shows when you last played.
- The cabinet launch animation defaults to **Off**. Existing **Hold Start** and **Always** choices are respected. Holding Start in the game slideshow launches directly unless **Always** is selected, and releasing Start during the animation no longer carries the button press into the next screen.
- Refresh the offline catalogue to the November 8 export with 2,938 entries.

## v1.2.30 — 2026-11-08

- **A-Z** and **Neo Geo A-Z** now show the game's original release year beside its title. If the year is unknown, the space stays blank. The **Build date** and **MiSTer debut** views still show their respective dates.
- On cards with Downloader, **Options → Data → Update MisterZine only** is available even if Wi-Fi is still connecting at startup or the current version is already installed. Connect before running it. A failed automatic check retries after 15 seconds and spaces out further attempts. **App update** still appears in the game list when a newer version is found.
- The button hints use the last connected controller you used as soon as MisterZine opens. When upgrading with a single connected controller that has a saved mapping, its labels appear on the first launch. Sticks that share a USB adapter identity share its saved labels. Thanks to PhiLongTran for reporting the startup issues and suggesting original release years in A-Z.
- Refresh the offline catalogue to the November 8 export with 2,938 entries.

## v1.2.29 — 2026-11-07

- **Scan Neo Geo folder** now finds and launches cartridges from the same storage locations MiSTer checks, including USB drives and network shares. Rescan after plugging in or removing a drive to show the collection at the first matching location. Thanks to malento for reporting the missing USB games.
- Refresh the offline catalogue to 2,938 entries.

## v1.2.28 — 2026-11-07

- Neo Geo shortcuts and games found by the folder scan show arcade game details, including year, maker, genre, players and controls where known. The details are built in and work offline. All 161 recognised games have a gameplay screenshot, and 160 also have a title screen. MisterZine downloads the pictures on demand or through screenshot prefetch and keeps them on the card.
- Neo Geo versions share one game entry. A **+** marks multiple launch choices. In **Details**, choose between arcade and home cartridges, regional releases, prototypes and bootlegs. The original cartridge comes first when available, and MisterZine remembers your choice. Searching for a version such as King of Gladiator selects that version of The King of Fighters ’97. Each file and shortcut keeps its own launch settings.
- Grouped game titles dim when the scan finds none of their versions on the card. Pressing **Y** a second time closes **Choose view** and returns to the list. Thanks to malento for suggesting both changes.
- Refresh the offline catalogue to the November 7 export with 2,933 entries.

## v1.2.27 — 2026-11-06

- Turn on **Options → List → Scan Neo Geo folder** to find recognised arcade cartridges in `games/NeoGeo` without making MGL shortcuts. The option starts off, including after an upgrade. It supports loose `.neo` files, Darksoft sets and games inside a single ZIP. You can keep descriptive filenames such as `3 Count Bout (3countb).neo`. Thanks to ac3 for the suggestion.
- The scan skips Neo Geo CD and unknown games. An existing MGL takes priority for the same game path. Turning the option off removes the folder entries and keeps existing shortcuts available.
- Launch a previously scanned cartridge as soon as the list opens, including while the card scan is running. Tested on a DE10 with multiple games in one ZIP, a Darksoft set, and a ZIP larger than 4 GB on a read-only SMB share.

## v1.2.26 — 2026-11-06

- Recognise Neo Geo cartridge filenames such as `3 Count Bout (3countb).neo`, so a shared collection can keep its readable titles. The scan first tries the full filename without its extension, then checks the final parentheses for a known MAME or MiSTer set name. This works for `.neo`, `.rom` and `.zip` files, including regional sets. MisterZine launches the original shortcut with its full game path. Thanks to PhiLongTran for the example. Tested on a DE10 through the game's title screen and attract mode.
- Add built-in display names for the Midway T-Unit and Y-Unit arcade cores.
- Refresh the embedded catalogue to 2,933 entries for offline browsing.

## v1.2.25 — 2026-11-05

- Include Neo Geo arcade games in the normal app. The card scan recognises existing cartridge MGL shortcuts in the card root and underscore-prefixed MiSTer menu folders, using the shared arcade catalogue and known regional/revision aliases. Games appear as local arcade rows with screenshots, Favorites and Recents, retain their identity across unchanged shortcut moves, and reuse saved local rows at startup. Identical copies are offered as versions; different shortcut configurations remain separate. Launch rechecks the supported game and referenced core, then hands the original MGL to MiSTer unchanged. The normal launcher supplies the existing exit chord and Return after game; the separate test installation keeps its own settings and restrictions.
- Gather recognised Neo Geo games under one **Neo Geo** heading in **Core** view, including a single game and supported NeoGeo, NeoGeo_LLAPI and NeoGeoYC core variants. Add an optional **Neo Geo** A-Z view under **Available views -> Cores**, off by default, with the usual search, filters and saved default/last-view choices. **Filters -> Source/core -> Local -> Neo Geo** hides these games without hiding unrelated local games. Recognition covers arcade cartridge shortcuts; it does not import other systems, Neo Geo CD or unknown game filenames, create shortcuts, or supply games, cores or BIOS files. See the [Neo Geo user guide](docs/USER_GUIDE.md#neo-geo-games) and [catalogue coverage](docs/NEOGEO_CATALOGUE.md).
- Add **Source files** below **Sources** in Options -> List. The read-only page shows every Downloader INI location checked, whether each file was used, missing, unreadable or skipped, and the catalogue sources matched to its database sections. Used files appear first; skipped files explain why they do not contribute. The page distinguishes Downloader's implicit MiSTer Distribution default from an explicit database section and keeps sections with no matching catalogue source visible. It works with Sources set to either all or in INI and refreshes with the card scan. Long filenames wrap in landscape and portrait, and Back returns to the Source files row.
- **Send a report** now includes the same source-file information as the page, taken from the scan that supplies source filtering. Database URLs and INI option values are omitted. The scan still uses the first readable main INI at the card root or in Scripts and only reads drop-ins beside that file; inspecting other locations does not enable their sources. Unreadable drop-in directories are reported separately from empty ones.
- Rename the **Sources** choice **installed only** to **in INI**. Its behaviour and saved preference are unchanged: it checks which sources are configured in Downloader, not whether every game from those sources is installed. Help now points to Filters -> On the card -> found on card for hiding missing games. Thanks to PhiLongTran for reporting the confusion.
- Filters -> Source/core now puts Local first and sorts the other sources by their displayed names. Unknown values move to the end of filter sections; years and player counts keep their natural order.
- Add fourteen built-in core names from the catalogue, including Century CVS and additional TomSVR cores, so they are available before an online table refresh.
- Extend regression coverage for source-file origins, INI precedence and fallback, rescanning, narrow layouts, normal Neo Geo scanning and cache reuse, shortcut revalidation, and Neo Geo test packaging. The combined app's checks follow the new Options rows and view. Source files, both Sources choices, scrolling, Back, Rescan card and normal startup were tested on MiSTer Pi with saved settings preserved.

- Embedded catalogue snapshot refreshed (2,914 rows, 2026-11-05).

## v1.2.24 — 2026-10-26

- Dim the game list and artwork to half brightness while the view picker is open, making the choices easier to read. The popup and button hints stay at full brightness; closing it restores the normal screen. Tested and accepted on MiSTer Pi.
- Embedded catalogue snapshot refreshed (2,674 rows, 2026-10-26).

## v1.2.23 — 2026-10-26

- Y now opens a view chooser over the game list. Browse enabled views with Up/Down, select with A or cancel with B. The current view is marked; the fixed Edit available views row opens the same consolidated standard/genre checkbox editor as Options -> List -> Available views. Existing choices and startup settings carry over.
- Options -> List -> **Mature games** now defaults to **Hide**, matching the release tracker. Mature games are hidden from browsing, search, counts and the screensaver until Show or Pixelate is selected. Existing saved Pixelate and Hide choices are kept; Show previously used an unset value, so it changes to Hide once on upgrade and can be selected again.
- The view chooser and both routes into Available views were tested on a MiSTer Pi. Existing view selections and startup preferences are preserved.
- Embedded catalogue snapshot refreshed (2,661 rows, 2026-10-26).


## v1.2.22 — 2026-10-26

- Details says, under Source, whether Update All brings a game's source to this card, so a game that is not on the card comes with the reason. Three answers: "this card fetches MiSTer Distribution" when the card's `downloader.ini` has the database; "theypsilon Unofficial Distribution is switched off on this card; turn it on in Update All's settings" when Update All's built-in selection carries the database but the card's file lacks it; and "does not include bazset; add a [bazset/MiSTer_BAZSET] section to downloader.ini" for a source Update All does not carry, naming the section the tracker site's Sources menu hands out. The file is read at every card scan; before one, or without the file, the line says only whether Update All includes the source. Patreon early-access games keep their own line about the key they need, and games only on your card get none. Which sources Update All carries comes from the site's `releases/app.json`, now with an `in_update_all` field per source, with the built-in table as the fallback, so a source the site adds later needs no app release. Tested on a MiSTer Pi against its `downloader.ini`: MiSTer Distribution and Coin-Op fetched, theypsilon switched off, bazset outside.
- Options -> Controls -> **Exit chord** is now **Exit game with**; the choices and the saved setting are unchanged.
- The generated site tables gain asturur's database (asturur/Mister-cores) and the Power Spikes and System FL core names.
- A supporter code issued for MisterZine Plex or Jellyfin can share its month with an arcade code, so the registry accepts both.
- Credits: Bob Loblaw, Damon Brenner, J Kaess, José-Manuel Anguita, K64, Matthew Prather, Scott Ayers, Scott Learmonth, SneakingElephant and Trevor join the Patreon supporters.
- Embedded catalogue snapshot refreshed (2,647 rows, 2026-10-25).

## v1.2.21 — 2026-10-23

- Add arcade flyers as artwork. When a game has a flyer, choose **flyer** under Options -> List -> Art type to see it in the list, Details and the larger artwork view; games without one continue to show screenshots. Details and artwork let you browse every available screenshot and flyer, and flyers keep their original shape. The catalogue identifies flyer files separately from screenshots, so updating the catalogue does not replace or reclassify existing artwork. The app downloads a flyer when needed, validates the PNG size and dimensions before decoding it, and caches it on the card for offline use. The list's saved Art type now accepts gameplay, title and flyer; a saved video choice from the shelved preview experiment falls back to gameplay. Tested on a MiSTer Pi with live and uncached flyers, including list, Details, fullscreen artwork and offline reuse.
- Embedded catalogue snapshot refreshed (2,577 rows, 2026-10-23 Vancouver).

## v1.2.20 — 2026-10-22

- Add Snowfall under Options -> Screensaver -> Style. Pixels of the current screen drift down and away over five minutes, leaving black. Release order moves from bright to dark through a scattered 20% brightness range to spread the snowfall across the picture. A continuous stream of pixels in the original image's colours enters from above and keeps falling after the image is gone. Other buttons wake without acting. Tested and accepted on a MiSTer Pi.
- Find console, computer, other and utility cores inside underscore-prefixed subfolders, matching the folders MiSTer's menu opens. Cores filed in places such as `_Computer/_Other` and `_Console/_Handheld` now appear and launch from the list; unreadable subfolders do not prevent the rest of the scan.
- Console, computer, other and utility cores at the top of their usual folder now take priority over copies in subfolders. A newer test build filed away no longer changes the listed status or takes over when launching; subfolder copies remain available when no top-level copy exists.
- Embedded catalogue snapshot refreshed (2,544 rows, 2026-10-22 Vancouver).

## v1.2.19 — 2026-10-22

- The list wraps around at its ends, as Options already did. In every view a single Up on the first game goes to the last one and Down on the last game goes back to the top, and the L/R jumps wrap the same way: L on the first letter, month, year, manufacturer or core goes to the first game of the last one, R on the last back to the first, landing as any jump does. Holding the button still stops at the end, so a long held scroll never runs past it; only a fresh press wraps. Asked for on the MiSTer forum for the A-Z view, like the MiSTer menu. Tested on a MiSTer Pi.
- Embedded catalogue snapshot refreshed (2,546 rows, 2026-10-22). The site no longer lists MeatCores (Meathax), or the games Ongo's database carries on Meathax's cores.

## v1.2.18 — 2026-10-22

- Background patterns, a new Supporter extra from the October 2026 code: Options -> Display -> **Background** lays a faint pattern wherever the background colour shows, behind every page, in a colour a little off the theme's own so it follows every theme. There are 21: thin, medium and thick lines, a diagonal grid, a checkerboard, crosses, polka dots, hexagons, iso cubes, houndstooth, plaid, argyle, zigzags across and down, ripples from a corner, contours, pulsar (the ridges from Unknown Pleasures), a dither fade, the 10 PRINT maze, a circuit board and the MisterZine logo. **Pattern strength** (faint, light, medium or strong, steps of perceived lightness) and **Pattern direction** (auto, darker or lighter; auto moves away from the panel colour and turns back near black or white) appear once a pattern is picked. Every step repaints the whole screen, so Options is its own preview. Saved under `members` in settings.json as `background`, `background_strength` and `background_direction`. The public build carries only the hook that paints a full-screen picture where the ground colour would go. Tested on a MiSTer Pi: drawing a pattern the first time takes 1 to 44 ms, it is kept after that, and scrolling and page changes take as long as on a plain background.
- Eleven new themes from misterzine.fyi: Merlot, Woodgrain, Moss, Lagoon, NeXT, Clay, Pocket, Beige, Super, Platinum and VIC-20, several of them gentler, with less difference between text and background. The 28 themes are now listed from the lightest background to the darkest.
- Try a theme or a background pattern without a code. In Options the Theme and Background rows step through every theme and pattern as they would for a supporter, repainting live, with "(unlock)" after the name; nothing is saved, and it all goes back when you leave Options or the screensaver starts. A on either row opens the code screen, and a code that covers the extra keeps what you were trying.
- Themes, Group tallies and Background patterns leave beta: a code that covers them turns them on with Show beta features off, and Group tallies are on by default. The code screen for a Supporter extra no longer says "including after beta".
- Credits: Individual joins the Patreon supporters.
- Embedded catalogue snapshot refreshed (2,727 rows, 2026-10-21).

## v1.2.17 — 2026-10-21

- Fold the games of one core update into one line: core batches, a free beta of its own that shows with Show beta features on, like the site's batch rows. In the Build date and MiSTer debut views, three or more games on one core that share the view's date (the same build date, or the same debut) become one closed line named after the core, "Namco System 1 update (19)", or "Taito G-NET debut (22)" when every game in it is new. A opens and closes it with the same plus and minus as a same-game group, its games follow indented with their own Details, stars and launches, and the picture pane lists the core, its source, the number of games, the date and the titles. A game in a same-game group stays in that group, so nothing nests two deep. While you search, each match shows under its core's line, open, with "(1/21)" when only some of its games match; A closes one for the rest of that search, and clearing the search puts the lines back as they were. Your access lists Core batches as a free beta. The umbrella renders that search "turtles" now show Turtles under its Konami batch, and batch-h/batch-t record the fold. Tested on a MiSTer Pi, including launching a game from inside a batch and returning onto it.
- Fetch the site's source and core tables while running. After each catalogue check the app downloads `releases/app.json`, the source names, `downloader.ini` sections, opt-in database URLs and multi-game core names the site's release tracker shows, keeps it as `cache/app.json`, and lays it over the tables built into the release. A source the site starts tracking now gets its name, its core labels and Installed only hiding it on cards without its database, without waiting for an app release; before, each new source needed one. A missing or malformed file leaves the tables in use as they are, and tables that change without the catalogue changing relabel the list and rescan the card. `cmd/mzgen` now reads the same file to build the built-in fallback, instead of scraping the site's page; the site writes it from that page on every export. Tested on a MiSTer Pi with a build that did not know jlrh or shmupfan: their games hid within seconds of the first check, the cached copy applied at the next start, and a corrupted cache was ignored and replaced.
- Add two arcade databases the site now tracks: jlrh's (jlrh/jlrh-misterfpga-db, his "FF" cores for Konami, Gaelco, Seibu, SNK, Tecfri, Technos, Cidelsa, Video System, Inder/Dinamic and Taito games) and shmupfan's (1945k III, Dooyong, Data East DEC-8, Tecmo 16-bit and Taito G-NET), with their source names, Downloader database details (shmupfan's is a plain `db.json` under a `[shmupfan]` section) and the names of their multi-game cores. Tested on a MiSTer Pi: hidden under Installed only without the databases, current builds recognised with them.
- Credits: Chris.R3x, David Thong, lil' ecto-1, Robbie and TomSVR join the Patreon supporters.
- Embedded catalogue snapshot refreshed (2,707 rows, 2026-10-21).

## v1.2.16 — 2026-10-20

- Same-game groups (the free beta) leave the number of versions off their line by default and mark it with a bigger plus: five pixels across in the list's font, so the sign stands out in its own column, with the minus of an open group matching it; the `+` in ordinary text keeps its short arms. A new last row in Options -> List, **Version counts**, shown while groups are on, puts the number back after the name, "(2)". Saved as `version_counts` in settings.json. The picture pane now says "Arcade / 2 versions" instead of "2 cores", whatever the row is set to: a group can hold two MRAs on one core (The Simpsons) or two cores from one source (Point Blank 2), and the number counts the versions it opens onto. The new row is last in List so the Options walks in `render_all.py` stay put; the umbrella renders were rerecorded after a pixel diff, which showed only the mark cell and the count changing. Tested on a DE10 and a MiSTer Pi.
- Fix MiSTer freezing when F9 was pressed on a keyboard just after the menu button. The menu button hands the screen to Main, and the app takes about a second to notice and put tty2 back in text mode; Main's F9 (its terminal) switches to tty1 and waits for the switch without a time limit, and while tty2 is still in graphics mode the kernel drops that switch, so Main waited for good, ignoring its menu, the controllers and every MiSTer_cmd line until a reboot. Once the app has exited, the launcher now looks for a Main blocked waiting for a console (`VT_WAITACTIVE` in `/proc/<pid>/syscall`, for Main, Console Mode's Main and Degauss) and makes the switch it is waiting for, before restoring the menu. Reproduced and verified on a DE10 with a virtual keyboard pressing F12 and then F9 half a second later.
- Credits: ayoub mardashti and tom2004 join the Patreon supporters.
- Embedded catalogue snapshot refreshed (2,581 rows, 2026-10-20).

## v1.2.15 — 2026-10-19

- Filter by core. Filters -> Source is now **Source/core**, and a source opens (Right, or X) into its arcade cores, the way a decade opens into years: first one **Single-game cores** row for all its cores that run one game in that source, then each core that runs more, A-Z and named as in the Core view. A toggles a row, Y shows only that row, a source with some rows off shows `[-]`, and turning every row off is the same as turning the source off. A source with only one row to show (a single core, or only single-game cores) does not open. Single-game cores turned off stay off as the catalogue adds more, and a core that gains a second game moves to its own row and keeps its choice. A core two sources ship, as Ongo repackages blahm1d's, is a separate choice under each. Console and computer cores stay under Type. Tested on a MiSTer Pi.
- Credits: Brian joins the Patreon supporters.

## v1.2.14 — 2026-10-19

- Add four arcade databases the site now tracks as catalogue sources: TomSVR (TomSVR-Arcade-Cores), decoryah, ppriest and Gm0rk, with their source names, Downloader database details and the names of their multi-game cores (PlayChoice-10, Bally/Sente, Seta, Konami GX, Metro, Taito L, IGS PGM2 and others). Their games now carry their own source names instead of a raw source id, and Options -> Sources set to Installed only hides them on cards without the database, as for the other opt-in sources; before, that setting could not hide them. Tested on a MiSTer Pi.
- Read build dates that end in a letter. A core rebuilt on the same day ships as, for example, `metro_20261018c.rbf` or `PGM2_20261017e.rbf`; such files counted as undated. They now count as dated builds of their core, the later letter is the newer build, and the list compares them with the catalogue's build date as usual.
- Match ppriest's PlayChoice-10 MRAs to their own games. Each names the PlayChoice-10 BIOS (`playch10`) as its setname and the game only in its ROM zip list, so a card's own copies all collapsed into one game. A BIOS setname now gives way to the one other set the file loads, as on the site; "PlayChoice-10 (three channels)", which loads three games, stays the BIOS. Cached MRA headers are reread once after the update.
- Credits: Dr. Octagon, jason miller, Landork, Malcove, Mike the Janitor, Raphael, Samantha and Trey S. join the Patreon supporters.
- Embedded catalogue snapshot refreshed (2,564 rows, 2026-10-19).

## v1.2.13 — 2026-10-18

- Add Ongo's arcade database as a catalogue source, including its source name, core names and Downloader database details, so its listings can appear in MisterZine.
- Name the two-pad coin-button Exit chord "Select on two pads", matching the MiSTer button slot it reads; explain that Select is the coin button in most arcade cores.
- Embedded catalogue snapshot refreshed (2,148 rows, 2026-10-18).

## v1.2.12 — 2026-10-17

- Add two more Exit chord choices in Options -> Main menu shortcut: Start on two pads and Coin on two pads. Start, or the coin button (the Select slot in MiSTer's define-buttons screen), held for one second on two controllers at the same time leaves the game, the way a cabinet's P1 Start + P2 Start leaves a frontend; no game asks for either hold, so neither can go off by accident during play. The two one-pad chords stay as they were. The watcher counts the pads holding the button and runs one hold timer across them instead of one per pad, so the chord fires on any two of the connected pads; a pad whose button sits on an axis is skipped as before, and a two-player stick that MiSTer sees as one pad cannot use them. Saved as `start-two-pads` and `coin-two-pads` in `exit_chord`. Tested on a MiSTer Pi.
- Credits: Bert and coribald join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,531 rows, 2026-10-17).

## v1.2.11 — 2026-10-17

- Add a view for every catalogue genre, off by default: Shoot 'em ups, Fighting, Beat 'em ups, Run 'n guns, Platformers, Arena shooters, Fixed shooters, Rail shooters, Light gun, Racing, Maze, Puzzle, Sports, Tabletop & quiz and Other. Each lists the games the catalogue labels with that one genre, A-Z like the A-Z view (letter headers, L/R letter jumps, same-game groups), with search and filters applied on top, and the top bar names it "Shoot 'em ups A-Z" and so on with the count of games shown. A new Genre views row in Options -> List opens a checkbox page like Views that counts "Genre views (N of 15)"; a view turned on joins the Y cycle after Favorites and Recents, takes part in Remember last view and Default view, and turning off the one the list is in moves to the next view on. The choice is saved as `genre_views_on` in settings.json, on by name, so a fresh or upgraded install gets none. The views come from a table in `data/sort.go` (settings name, catalogue label, page label), the harness takes `-genre-views`, and the new Options row shifts the positional walks in `render_all.py` and the Linux list_prefs test, with the affected Options goldens rerecorded after a pixel diff.
- Catalogue genres are now fifteen, derived from the subgenres in MAME's catver.ini instead of its top level, so beat 'em ups, run 'n guns, shoot 'em ups, fixed shooters, arena shooters, rail shooters and light gun games are genres of their own rather than Fighter, Platform and Shooter (misterrocks on the MiSTer forum asked where the genres came from). The site's importer did the remapping and the live catalogue already carries it; the embedded snapshot in this release does too. A Genre filter saved under the old names (Shooter, Fighter, Platform and so on) matches none of the new ones, so every genre shows until you untick again.
- Fix Space typed into a search on a USB keyboard with a Button mapping profile, which changed the view instead. The keyboard's receiver presents several input nodes on one port and the controller identity hashes the port, so the profile set up on the keyboard's Consumer Control node (57 -> space, the keyboard default) also applied to the keyboard node, and a profiled input dropped the key's text: Space was always Y. A typing keyboard's profile that restates a key's keyboard meaning now keeps the text, so Space changes the view until a search has begun, then it types ("street fighter" can be searched again). Boards without a mapped pad also see Main's virtual input, which re-types a keyboard's Space as a textless Space: a typed Space now holds the key down so the echo folds into the press, and a textless Space within 150 ms of a typed one is ignored, while a pad's Y through Main keeps working. Letters mapped to actions and arcade panels are unchanged.
- Credits: Rikkert ten Klooster joins the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,531 rows, 2026-10-16), carrying the fifteen genres.

## v1.2.10 — 2026-10-16

- Fold the same arcade game on two or three cores into one line in the list: same-game groups, a free beta that shows with Show beta features on. The catalogue marks these games (37 groups at release, such as Rainbow Islands on bazset's and Jotego's cores, or Boogie Wings on three), and under the Updated, Debut, Year, A-Z and Maker orders each becomes one closed line: a muted plus, the game's name and the number of versions in brackets, "(2)". A opens it, the plus turns into a minus, and each core's version follows, indented one letter; A on the open line closes it again. The versions keep their own Details, stars and launches, and the grouped line has none of its own. While closed, its date is green when any version inside is new or rebuilt since your previous visit, and the cursor stays on it across a list refresh. A group that filters or search leave with one version shows as a plain row, a playable copy from your card that sits under a greyed catalogue row folds into that row's group, and the Core, Favorites and Recents views never group. Groups start closed each time the app starts or the catalogue refreshes. With Show beta features off the list stays flat as before, and switching it rebuilds the list around the game under the cursor. Your access lists Same-game groups as the free beta in place of the ROM report.
- Let everyone use the ROM report, without the beta switch. The ROM report row under Options -> Data -> Rescan card always shows, without the beta sign, and lists in `misterzine/rom_problems.txt` the zips to add or replace and each MRA with a problem; the card sweep writes the file after every scan.
- Let everyone use Button mapping, without the beta switch, in place of the Button labels and OK button rows in Options -> Controls. A label style or OK button choice saved before still applies to any controller you have not mapped; mapping a controller replaces it for that one. Keyboard use stays the child row under Button mapping while a keyboard is attached, and the Button mapping page drops its beta sign. Its code now lives in this repository (`internal/app/controls*.go`, `internal/controls`, `cmd/misterzine/controls.go`), and CI checks its renders against `testdata/render_golden_controls.json`. `docs/BUTTON_MAPPING.md` and the user guide describe it without the beta switch.
- Credits: cinestubborn, Mike Puelinckx, Princess Amber and Stephen Kinch join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,524 rows, 2026-10-16).

## v1.2.9 — 2026-10-14

- Show fan patches from Arcade Patches (arcadepatches.com, by strygo). Games with an English translation, restoration, enhanced edition or arranged soundtrack patch, such as Vampire Hunter 2 (Night Warriors 2), list them at the end of Details with version and date, and say whether the built patch is on the card or where to get it. A patch you have built and copied under `_Arcade/_Arcade Patches` now appears as a version of its game, picked with Left/Right, instead of as a separate game. Filters gains a Patches section (Translation, Restoration, Enhanced, Arranged soundtrack, None) after Genre. The embedded catalogue in this release carries the patch data, as does the live one from the site.
- Smooth the scrolling of a version name too long for its line in Details. The label now moves one pixel every second display refresh, in step with the vertical blank, instead of on a 30 fps timer that drifted against the refresh and hitched.

## v1.2.8 — 2026-10-14

- Options -> List -> Mature games: show, pixelate or hide. The catalogue now marks games with adult content, from the Mature marker in MAME's category list (catver.ini) plus the site's own corrections, 29 games at release, mostly strip puzzle and mahjong games such as Gals Panic, Fantasia and Super Model. Show is the default and changes nothing. Pixelate draws their screenshots as coarse blocks everywhere they appear: the list, Details, the full-screen shot and the launch cabinet. Hide removes them from every view, search, the counts and the What's new line. Both keep them out of the screensaver. A copy of a mature game from your card's own MRAs, matched by setname or parent, is covered too. The setting is saved with the other Options and named in Send a report. The release tracker on the site has the same switch in its Menu.
- Make Options -> Prefetch shots reach its total without a restart (reported by Gadget). The count is of pictures, not games, and pictures two games share (86 in the catalogue, such as Kickle Cubicle and Meikyu Jima) were listed twice: the total counted both, the download only one. A refreshed list of the same length also kept the old list's count, and a recount racing a download could drop one. The list is now deduplicated, any change recounts, a stale recount is discarded and downloads during a recount are kept. The User Guide explains what the count is.
- Give vertical local games without a screenshot a readable Details box (reported by Gadget). Andromeda, an HBMame set on the card with no shot on the image service, carried a bare 3:4 picture size, and the rule that never enlarges a picture past twice its size made its box 6 pixels wide, so "no shot" spilled out of it. Local games now get a 240x320 or 320x240 stand-in size, and a placeholder whose word does not fit its box stays empty.
- Recognize rossops' Sega Y Board database as a source. Like the other opt-in sources it is hidden until its section is in downloader.ini. The Sega X Board core's name follows the site ("Sega X Board").
- Credits: Leetirl, Nero, pagename? and unastrike join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,516 rows, 2026-10-14).

## v1.2.7 — 2026-10-14

- Launch games whose MRA name ends in a dot. Dragon Ball Z V.R. V.S. (`Dragon Ball Z V.R. V.S..mra`) and S.O.S. (`S.O.S..mra`) said "Cannot launch: target missing or invalid" on Start although their details listed the file, while MiSTer's own menu started them (issue #12, reported by dominiquepayton-arch). The check that keeps a launch on the card refused any path containing two dots in a row, which these names have before `.mra`; it now refuses only a path element that is exactly `..`. Confirmed on a MiSTer Pi, where both games start.
- List a game set that names its BIOS set as a local game. Local MRAs whose name carries the word BIOS are skipped as system BIOS files, and Street Fighter III New Generation's set is called "(Asia 970204, NO CD, BIOS set 1)", so a copy on another CPS3 core (Jvcps3) never stood in under the catalogue's jtcps3 row, while that core's 2nd Impact and 3rd Strike did (issue #13, reported by dominiquepayton-arch). The word in brackets now does not count; files such as "PGM (Polygame Master) System BIOS" are still skipped. Confirmed on a MiSTer Pi with a copy on another core.
- Fold accents in the Credits page's names. Supporter names come from Patreon as typed, and the bitmap font has no accented letters, so "Anders Öhlund" read "Anders ??hlund"; the page now folds them as the list and details already do ("Anders Ohlund"). The app fetches the supporters list from the site, so v1.2.6 and earlier showed it that way already.
- Credits: Ambalek, Anders Öhlund, Cameron Tinker, David, David Broadwick, Imran Ladha, Joe Musso, Jordan Rich, Karl Otty, Rory Clare and Tiffany Salem join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,508 rows, 2026-10-14).

## v1.2.6 — 2026-10-13

- Fix MiSTercade V2 directions being ignored during Button mapping setup with beta features enabled (reported by ctrain1985). Its firmware reports each direction as both a button and a directional axis, which setup mistook for two controls pressed together. Setup and hold gestures now recognize those paired reports as one direction, while keeping genuinely separate buttons separate. Existing mappings, including mappings saved using the directional axes, remain usable. Verified on a MiSTer Pi with emulated MiSTercade V2 input reports and the attached Brook controller; a physical MiSTercade V2 was not available.
- Embedded catalogue snapshot refreshed (1,504 rows, 2026-10-13).

## v1.2.5 — 2026-10-11

- List the card's own games from the first frame. Games whose MRAs the catalogue does not list, such as a ZN-1 set or the Unlocked CPS2 hacks, were found only by the card scan after every launch, and on a full 2 TB card that scan took 15 seconds: the list opened with some 860 games and grew to 1,022 once it ended, which read as MisterZine forgetting them (reported on Discord by ctrain1985, with a card report). Each complete scan now saves its local rows to `misterzine/cache/local_rows.json`, and the next launch lists them with the catalogue before the scan has run; the scan still replaces them when the card has changed, by generation and field for field, so a retitled MRA also updates, and a file of another version or one that does not decode is ignored with one log line and rewritten by the next scan. The startup log and the report's LIST line say when the rows came from the last run's scan. On a MiSTer Pi 315 saved rows cost 150 ms at start.
- Add bazset as a source, an opt-in database like MeatCores (Kaneko EXPRO-02, Chase H.Q., Night Striker, Rainbow Islands and others), with its section `[bazset/MiSTer_BAZSET]` in `downloader.ini`; a card without it keeps its games out of the list under Installed only, as for every other source.
- Credits: DJ METH LAB FOR CUTIE, Fabien Lafarge, GASQBDUV, Jerry Blade, Jon Anderson, Lon Seidman / Lon.TV, Mark Paterson, Steve Randall and nuxvomo join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,480 rows, 2026-10-11).

## v1.2.4 — 2026-10-09

- Follow the games started from a MisterZine opened through Scripts. MisterZine opened by Scripts -> MisterZine-Run, which is how Console Mode's Load Script and Degauss's Scripts list open it, runs without the helper that opens the main-menu entry, so nothing watched the game it started: the exit chord did nothing and Return after game never reopened MisterZine (issue #7, reported by RonanGH). The app already writes a marker before every launch, and the helper's own sessions consume it; a marker that turns up while the helper idles is now followed the same way, so the chord leaves the game and, with Return after game on, MisterZine reopens on it. A marker older than the helper's start is ignored. Confirmed on a DE10 with the stock menu and with Console Mode 1.1.4.2's Load Script.
- Read the folders inside a game's alternatives folder, two deep, and join a patched set to its game. Insert-Coin's Cave CV1000 pack files its trainers as `_Arcade/_alternatives/_Akai Katana/_trainer/Akai Katana (...).mra`, one folder deeper than the scan looked, so they never appeared (reported on Discord by PhiLongTran, who had copied them up a level to see them). Such a trainer keeps the game's name and core but has a setname of its own and names no parent, so by setname alone it would stand as a second game of the same name; when the archives it loads besides its own set's include the one named after a same-named game on the same core, it joins that game as a version, which the picker shows by its folder and file name (`_trainer/Akai Katana (...).mra`). Shared archives of differently named games (a BIOS, sound samples) never link. The scan's header cache gained the other archives a file loads, so the first launch after updating rereads every MRA once. Confirmed on a MiSTer Pi with the pack: each of its eleven trainers is its game's second version. The matcher's first version compared every file with every game and cost that Pi two minutes a scan; it now matches setnames first and compares plain titles in place, as the general string routines cost tens of microseconds a call on the boards' ARM cores, and a warm scan takes 1.2 s there as before.
- Hold the card scan while the screen is in motion. The ROM check has waited for a held key or a transition to end since v1.2.3, but the card scan before it never did, and its four passes ran under the first seconds of scrolling after every launch: on a MiSTer Pi a 6 s hold from the first frame lost 11-16 frames of 350, and 27-28 when the scan's caches had to be rebuilt. The scan now waits between rows and folders while a key repeats or a page, layout or list scroll runs, beside the ROM check's pause, and goes on as soon as the motion ends: 1-2 frames over budget warm, 1 cold, at 60 fps.
- Correct the user guide on leaving a game: Reset in MiSTer's OSD restarts the game and Exit closes the OSD; the System page's Reboot, pressed briefly, is what reloads the menu. Troubleshooting notes the Scripts case above, and `docs/CODES.md` lists what each code month unlocks.
- Let the menu-entry test wait for its fake helper's command line, which Linux fills a moment after the process starts; one CI run had read it empty.
- Credits: Dong-hyeon Park, Eric O, Lucas Azevedo, Michael, Stefano Mazzola and Yunho Nam join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,442 rows, 2026-10-09).

## v1.2.3 — 2026-10-07

- Make the ROM check stay out of the way. Every launch after the card scan checked some 3,000 MRAs against their zips for a minute on a DE10 (40 s on a MiSTer Pi), on the core the drawing shares, so holding a direction in the first minute stuttered. The check now keeps its verdicts in `misterzine/cache/roms.json`, stamped with the size and time of each MRA and of every archive it names, and a later launch rereads only what changed (3,162 MRAs: 39 s before, half a second with the file, on a Pi). A verdict that depended on a core's beta status, or one made under a `mame` folder at the card's root, is checked again. The check also waits while a key repeats or a page, layout or list scroll runs, and it and the card scan run on their own threads below the drawing's priority. The screen-lost probe, the updater poll and the first catalogue check also run less eagerly at start.
- Keep holding a direction at 60 fps once a controller has a saved profile. With Button mapping set up, the bottom bar rebuilt every button name on every frame, which cost more than drawing the list; the names are now kept until the controller, the profile or the label set changes. A MiSTer Pi went from 46 to 60 frames a second with a direction held.
- Ship one app for everyone, and unlock the Supporter extras with a code. v1.2.2 split Stable from a members-only MisterZine Arcade BETA; that split is gone, with its install scripts, its switching screens and the betas repository. Everyone installs the same app from this repository's releases, and the six-digit code from the MisterZine Patreon post, entered in Options -> Operation -> Your access, unlocks the Supporter extras forever through the code's month: a newer code includes earlier features, an older one never reduces access, the same code works in every MisterZine app, and the unlock survives updates and a reinstall that keeps preferences. Your access lists the saved month and every feature with its status (Unlocked, Beta off, Available, Free beta, Needs a month or newer); with no code it says **No code entered**. A star marks a Supporter extra and the Greek beta sign an experimental one. **Forget code** at the bottom removes the saved unlocks on this device after a two-second hold on A; the settings and the Beta toggle stay, and the code works again when entered. The members' extras, Themes and Group tallies, are the first two Supporter features, with October 2026 as their earliest month.
- Keep Show beta features a plain switch for the free betas. It lives under Operation, off by default; on, it enables the free beta features (Button mapping and the ROM report) with no code, and a Supporter beta also needs a qualifying code. Off, it hides and stops them and keeps their preferences. Your access groups Supporter extras apart from Free beta features and, with Beta off, says where to switch it on.
- Add Button mapping, a free beta, in Options -> Controls. A controller the app has not met is offered setup only when something is pressed on it, and that press does nothing else: **Begin setup: hold one button**, or **Not now: hold two buttons on any device** (Esc on a keyboard), which defers that one device until its next fresh press. A keyboard first chooses whether it stays a keyboard, typing into search, or acts as an arcade control board; **Keyboard use** in Options changes that later. Setup asks for six basic controls, Right, Left, Down, Up, OK and Back, refuses duplicates and reserved keys, and saves them together at once; an arcade stick MiSTer has not defined has both directions of each axis captured. The check table that follows lists every physical input with its code, its MiSTer slot or key, the name MisterZine prints for it and its action; a press lights its row and scrolls it into view, nothing launches or types while the table is open, and the screensaver stays away. Holding a button edits it: **Change action** saves at once and, for the other half of OK/Back, Left/Right or Up/Down, offers a swap between two tested buttons with a preview of both; **Change OSD label** picks the name the bottom bar prints from grids of letters, PlayStation symbols, colours and fighting-game abbreviations, with **Use default name**, and is offered only for actions a hint can show, so direction and Menu names stay as they are. Each physical controller is remembered on its own, by its hardware identity or else its USB port, in `misterzine/controls.json`; another unit of the same model starts from it as a default and keeps its own settings; old custom names, OK-button choices and MiSTer Menu chords carry over. With Beta off, the former OK button and Button labels rows come back with their saved choices. `docs/BUTTON_MAPPING.md` describes it.
- Let the ROM report be a free beta. Rescan card's child row in Data lists the zips to add or replace and each MRA with a problem in `misterzine/rom_problems.txt`, with Beta on and no code.
- Regroup Options: Your access, Show beta features and Troubleshooting sit under Operation; the ROM report sits under Data; all five sections start collapsed and remember what was opened until the app restarts. The star and beta markers draw in the warning colour, including on locked rows. Group tallies, for members, print in parentheses beside the group name rather than at the row's right end. The code and access screens keep their text inside the safe zone, wrap without a lone word on the last line, keep the footer on short layouts and keep the selected feature through a refresh.
- Carry a local game's star, remembered version and recent launch into the catalogue when the catalogue lists the game before the launch's first card scan has finished. The handover ran only for rows the scan had already produced, so a game added by hand could show unstarred; the first complete scan of a run now moves them, and a star lost this way comes back on the next launch.
- Fix the same shortcut failure with Degauss 1.0's bundled menu core. Existing shortcuts automatically select that core when Degauss is configured, and quitting returns to it. Older Degauss installations without the bundled core retain their existing launch path.
- Fix the main-menu shortcut under Zaparoo's custom MiSTer program. The shortcut now selects Zaparoo's menu core directly, preserving the request to open MisterZine, and an active Zaparoo Frontend hands over the screen through its console protocol. Existing shortcuts update automatically. Quitting returns to Zaparoo; F12, Open at boot, Return after game and the exit chord keep working.
- Name the Options row that opens the access page "Your ★ and β access", the two marks the page sorts its features by, and put Keyboard use under Button mapping as its child row. The branch mark in front of a child row now starts one pixel below the cell's top, clear of the row above.
- Keep two test runs on one machine out of each other's way: the check for a running Update All or Downloader, which scans every process for those script names, counts only scripts under the test run's own folder when `MISTERZINE_UPDATER_SCOPE` names one, which the test suites set. On a MiSTer nothing changes.
- Let the debug server serve a CPU profile (`/api/profile?seconds=N`) and a heap profile (`/api/heap`) of the running app, which is how the bottom-bar cost above was found.
- Credits: DeaconBlooze, Fran, it, Jared Boehm, Javier Morales Quiroz, John Blackburn, MiSTer Vibe Cores, Noxsicarius and Red Wolfy join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,435 rows, 2026-10-07).

## v1.2.2 — 2026-10-01

- Name the two builds Stable and Beta. Stable is this repository's releases, which everyone gets; Beta, MisterZine Arcade BETA, is what Patreon members get first and what their code unlocks. Beta shows as MisterZine Arcade BETA in MiSTer's main menu (`MisterZine Arcade BETA.mgl`), and Stable keeps MisterZine Arcade. Each build's launcher writes its own entry and removes the other build's, and the old `MisterZine.mgl`, when it starts, and the scripts that move a card between them give the entry the chosen build's name, so a card lists one entry whichever way it went. The way back from Beta is now MisterZine-Switch-To-Stable, and the scripts, the pages and the notices say Stable and Beta rather than free. Uninstall removes either entry. An NFC tag or `bootcore` line that names the entry needs the one for the build on the card; Troubleshooting says so.
- Ask once, on a card that had Beta and now has Stable, whether to go back to Beta. MiSTer Companion's Install Center rewrites MisterZine's Downloader entry to Stable's releases, and so does copying Stable's `downloader_misterzine.ini` again, so the next Update All could put Stable in Beta's place without the member choosing it. When the card holds a members' unlock (`misterzine/beta-unlocks/`), the entry follows Stable's releases and the member's own `Scripts/MisterZine-Install-Beta.sh` is there, a page at start says so: holding A for two seconds runs that installer on the update screen, which offers the restart into Beta once it has finished, and B keeps Stable. Either answer is the last (`arcade_back_asked` in `settings.json`). Every other card sees nothing new. Confirmed on a MiSTer Pi, the hold running the installer through Downloader.
- Build Beta in the members' repository and publish it on a repository that holds downloads only, `misterzine-arcade-betas`, whose `main` branch serves the members' Downloader database, `beta.json.zip`, and `catalogue.json`, which Beta checks for updates. The members' extras are closed source and never enter this repository. This repository's release workflow now refuses `-beta.` tags; `tools/make-db.py` addresses a beta's files on the betas repository's releases and ships `MEMBERS-LICENSE.txt` beside the MIT licence when the members' tree provides it; `tools/verify_package.py` refuses files addressed on the other build's repository; and `tools/beta_batch.py new --batch-file` writes the access batch where the members' repository keeps it. `buildinfo.FreeDBURL` and `BetaDBURL` name the two databases, and a test keeps `deploy/channel.py`, Stable's drop-in and the release check in step with them. `docs/BETA.md` and `docs/BETA_RELEASE_NOTES.md` moved to the members' repository, where the guide is the betas repository's README. Confirmed with a rehearsal: a Beta build published there, installed on a MiSTer Pi from Scripts through Downloader, unlocked, and switched back to Stable v1.2.1.
- Keep a Beta card on Beta. The code screen no longer offers a way to Stable itself; on a card unlocked for an earlier batch, where a member whose membership has lapsed stands, one line names MisterZine-Switch-To-Stable in Scripts, and a first install sees none. An unlocked Beta whose Downloader entry follows Stable's releases, or has none, points it back with `channel.py beta --point-only`, which rewrites the entry and runs nothing else, and says "Update All keeps Beta now"; a locked one leaves the entry alone. Catalogue news waits until the code is in, since the list it describes is out of reach: the code screen's top bar used to show "1 new, 37 updated". Confirmed on a MiSTer Pi.
- Let Beta keep the ROM check's findings on the card: when the background check after a card scan finishes, `misterzine/rom_problems.txt` lists the zip files to add or replace, one to a line, then each MRA with a problem and what it is, and Filters -> ROM check names the file. Stable writes nothing yet.
- Make room in Stable's code for the members' extras, which live in the members' repository and build with `-tags arcade`: every screen draws from one palette, Unit-01, which the members' build can swap for another; a group header can carry a short note at its right end; Options can take rows the members' build adds, marked with a new ★ glyph drawn in both fonts; the members' build can draw and drive a page of its own; and `settings.json` keeps the members' settings (`members`) through Stable's own saves. Stable draws, offers and saves exactly what it did before.
- Credits: Aaron Whitmore, Christopher King, Daniel Nichols, Daniel oldaker and Nicholas Sakalidis join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,391 rows, 2026-09-30).
## v1.2.1 — 2026-09-29

- Open MisterZine Arcade on a MiSTer running Console Mode. Console Mode's installer puts `main=ConsoleMode/MiSTer_ConsoleMode` in MiSTer.ini, which replaces MiSTer's main program with Console Mode's own build. That build keeps the framebuffer console on screen and ignores F9, the key the launcher pressed to open it. The launcher parked on an empty console, pressed F9 twenty times and gave up, leaving a blinking cursor, whether the entry was chosen from MiSTer's menu after quitting Console Mode or from an item Console Mode lists (reported on Discord by Buu). Under Console Mode's Main the launcher now closes Console Mode's frontend if it is still up, puts a console the frontend left in graphics mode back to text, lifts a console switch lock and takes MisterZine's console directly. When MisterZine quits, or the exit chord leaves a game, it loads Console Mode's own menu core, which brings Console Mode back; MiSTer's menu core left a login prompt on screen. Return after game and Open at boot work under it too. Troubleshooting explains the old symptom and how to list MisterZine under Console Mode's Ports. Confirmed on a DE10 with Console Mode 1.1.4.2: the entry chosen after quitting Console Mode, from a Ports item and with Console Mode's frontend still up, then Return after game, Open at boot and the way back.
- Let Send a report say how the main-menu entry is set up. A MENU ENTRY section says whether `MisterZine Arcade.mgl` is on the card, and the old `MisterZine.mgl` too. It says whether the startup line is in `linux/user-startup.sh` and whether that file has Windows line endings, whether the helper that opens MisterZine is running or left only its pid file, which program MiSTer.ini names as `main=`, and the core name at the time: `misterzine` when the session came from the entry. The report also carries the last 100 lines of the helper's `watch.log`, where it records each opening. Buu's report could not say why the entry opened only a blinking cursor, because `watch.log` never went into it. The consent screen lists the new part. Confirmed on a DE10.

## v1.2.0 — 2026-09-28

- Add a Core view to the Y cycle, after Manufacturer. It lists the games under a header per core, named the way Details names it (Capcom CPS-1, Sega System 16B), with titles A-Z within each core, the original year in the date column, and L/R jumping from core to core while the core's name stays pinned to the top line. Arcade cores that run more than one game come first, A-Z, so a maker's boards sit together. Every core with a single game, 222 of the catalogue's 373 arcade cores and nearly all of them named after that game, is gathered under Single-game cores after them, so the arcade list has about 150 headers rather than 373 that mostly repeat the row beneath. A core gets its own header once it runs two games, games found on the card included. With non-arcade cores shown, Console cores, Computer cores and Other cores follow. Options -> Views lists it, on by default, and Default view offers it. The first switch into it sorts once, about 16 ms on a DE10 and a MiSTer Pi, as Manufacturer does.
- Add a 10 Hz scroll speed to Options -> Controls -> Scroll speed, before 20, 30 and 60: a held direction waits the hold delay and then moves ten rows a second, and Smooth scrolling glides each row over six frames. The preview shows four samples. A two-second hold moved 19 rows with Smooth scrolling on and 20 with it off on both boards. An unknown speed in the settings file now loads as the default 30.
- Say how many releases became up to date after Rescan card and after the card scan that ends an Update All run, such as "Newly up to date: 12 (9 updated, 3 installed)". Updated means the card had an older copy or one with an unknown build date; installed means it had none. The count covers the releases the scan screen totals, compared with the statuses on show when the scan started, and leaves out releases new to the list, gone from it, or unknown on either side, so a first scan never claims hundreds. A second line, "No longer up to date", appears only when something went missing or fell behind. Update All's screen says Checking card... until its scan finishes, and Options -> Last update result repeats the lines. A MisterZine-only update shows none.
- Keep the Picture layout's game details in one column beside the screenshot box on a horizontal screen, whatever the shot draws. The text started where the drawn shot ended, so a vertical game's narrower shot, or the full-width box of a shot still loading, moved it sideways by up to 47 pixels at 320x240 as you scrolled. A vertical shot is now centred in its box. Tate layouts are unchanged, since their text has little room to give. Confirmed on a DE10 across 23 horizontal, vertical and loading shots.
- Step the Select+Y layout change by displayed frames: twelve equal steps, one per frame, ending exactly on the settled layout. It used to follow the wall clock, so a late frame made the next step jump, the slow first frame ate into the motion, and the last frame could differ from the layout it settled into. While it moves, the decoder is asked only for the destination screenshot, and pictures that finish decoding wait for the end instead of repainting the whole screen; titles take their final "..." on the first moving frame instead of re-cutting it every frame, and no half row shows at the bottom. Measured on a DE10 and a MiSTer Pi: 13 frames a press, every step one twelfth, 16-17 ms apart with ordinary presses. One step costs 3-4 ms horizontal and 6-7.5 ms tate, which is close to the Pi's frame budget in tate, where very short taps can hold a frame.
- Let a notice in the top bar give way as soon as a button press changes what the bar would show. Y right after Select+Y names the new view at once instead of keeping "Layout: ..." for two seconds. Typing over a notice shows the search at once, where a jump's month used to stay up while searching. Leaving a screen takes its notice along, so a ROM warning from Details no longer follows to the list or Filters. Moves that leave the bar alone keep the notice until it expires, and changes the app makes by itself (a card scan, a catalogue update, the App update mark) still wait for it.
- Name the MiSTer main-menu entry MisterZine Arcade. The launcher writes `MisterZine Arcade.mgl` and removes `MisterZine.mgl`, in any capitalisation, when it starts, so an updated card shows the one entry without the player doing anything: the watcher notices its replaced program about two seconds after an update and restarts, or the next boot does it. The setname stays `misterzine`, so a `[MisterZine]` section in MiSTer.ini and per-core settings apply as before, and Open at boot and Return after game load the new path, space included. Uninstall and turning the main menu shortcut off remove the entry under either name. The app folder, the Scripts entries and the Downloader database keep the name misterzine. An NFC tag, a `bootcore` line or a script that names the old file needs the new one; Troubleshooting says so. Confirmed on a DE10 and a MiSTer Pi from cards with the old entry, through a reboot, Open at boot, Return after game and the `[MisterZine]` section.
- Treat a game on a beta core as beta whichever database its MRA came from, and let a missing `jtbeta.zip` stop Start only on a core the catalogue lists as Jotego's beta, the case v1.1.6 left open. Arcade Offset ships three MRAs with Jotego's key section: two Street Fighter III 3rd Strike hacks on jtcps3, a beta core, and The Simpsons (2 Players Free Play) on jtsimson, which is public now. As local games or stand-ins they were never beta, so Filters -> Type -> Beta off could not hide them, and the ROM check refused all three at Start, The Simpsons too, although Main only shows the missing file and starts the core. Each core's access now comes from its arcade rows in the catalogue, an MRA's `<rbf>` resolves to the core file Main loads, and a local game or stand-in on a gated core is beta, with its gate term. A part found only in `jtbeta.zip` that Main cannot load blocks Start only on a Jotego beta core; elsewhere it warns. Confirmed on a MiSTer Pi with the three MRAs: both hacks show the beta mark and Start refuses them without the key, and The Simpsons starts, with Main's "beta.bin not found" in a corner while the game plays.
- Make display setup its own installation step: the README's install steps start with it, and `docs/DISPLAY_SETUP.md` gathers the HDMI and CRT setup that Troubleshooting used to hold.
- Lay the groundwork for MisterZine Arcade's Patreon members' beta, built from the same source with a build-time switch: a code screen, install and switch-back scripts, a `-beta.N` release path with its own database on a `distribution` branch, and a beta update check, described in `docs/RELEASING.md` and `docs/BETA.md`. None of it is in the free build, and no beta has been published.
- Credits: Omar joins the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,389 rows, 2026-09-28).

## v1.1.6 — 2026-09-28

- Name both checksums in a Wrong ROM version warning, and say when MiSTer never reaches the right file. ac3 had put the right `p3.bin` (47504204) for Bagman (Stern Electronics, set 2) into `bagmans4.zip` and still got the warning: that MRA lists `bagman.zip` first, and MiSTer's Main takes each part from the first zip in the list that has it, by checksum or else by name, so it loads the parent's `p3.bin` and never opens `bagmans4.zip` for that part. The warning now reads `Wrong ROM version: bagman.zip (p3.bin) is 2a855523, the MRA expects 47504204; MiSTer never reaches the one in bagmans4.zip`, keeping its old start, since Start's one-line notice cuts the end off. A missing or unreadable zip that leads the text now also says which file Main loads instead. The User Guide explains the order and that the fix is for the MRA's maintainers, who need to list the clone's zip first; an MRA edited on the card is restored by Update All. Confirmed on a MiSTer Pi.
- Let Start launch an MRA that only MisterZine's own reader rejects. A syntax error in Go's XML decoder answered "Cannot read game ROM requirements" and Start refused the game, although Main's SAX parser pairs no end tags and forgives far more, so failing that reader says nothing about missing ROMs (ac3 asked how the check could know ROMs were missing then). Such an MRA now shows "ROM check incomplete: couldn't read the MRA's ROM list" as a warning; a menu file that cannot be opened or read still stops Start. None of about 7,900 real MRAs hits it. Confirmed on a MiSTer Pi with a deliberately broken MRA.
- Start Space Demon and Space Firebird. Both MRAs close their sample sections with `</ROM>`, which Main loads because it compares element names without regard to case, but Go's XML decoder stops at an end tag that differs from its start, so the ROM check said "Cannot read game ROM requirements" and Start refused both games (reported on Discord by dh3lix). The reader that already drops comments before the decoder now also lowercases element names, leaving attributes, text, CDATA sections, processing instructions and declarations as written, so the header and the ROM check read such files as Main does, and a header field after a mismatched end tag is no longer lost. Over about 7,900 real MRAs only these two games read differently.
- Give a card file that two sources ship under one name to the game whose core it loads. Coin-Op's Black Heart, a Patreon beta on the blkheart_mister core, and Kuze's free one on NMK16_Gunnail are both `_Arcade/Black Heart.mra`, and Coin-Op's Wardner and Jotego's beta Wardner share `_Arcade/Wardner (World).mra`, yet only one file can sit there. The card status only asked whether the path existed and the game's own core was installed, and Coin-Op and Jotego install a beta's core without the beta filter, so on a card with Kuze's database the Coin-Op beta read as installed and up to date, and Start ran Kuze's game (ac3 asked on Discord whether Black Heart had left beta). For a path several games name, the scan now reads the file's `<rbf>`, finds the core file Main would pick for it (the greatest file name starting with that name and `_` or `.`), and gives the file to the game whose core that is. The others read not found, and Details and Start say whose version the file is ("On the card, Black Heart.mra is the kuzecores (kuzearcade) version") rather than naming a missing core; their own alternatives stay launchable, and a remembered one still carries the ROM mark. A game whose own core is missing keeps saying so. With no game matching the file's core, or several, nothing changes. A card report lists each shared path, and Troubleshooting's test launch takes only a main version Start could launch. Confirmed on a MiSTer Pi, with Kuze's Black Heart MRA placed on a card that holds Coin-Op's core.
- Count Filters -> On the card and ROM check within the other filters and the search, as every other section does. They counted the whole catalogue, so with Type -> Beta off "problem in launch version" still counted each beta game missing its `jtbeta.zip`, and choosing it listed fewer games than it said (reported by ac3). Each section's own choice is left out of its counts, "everything" is that section's total, and a count reads (0) rather than disappearing when nothing matches. The card scan's result screen keeps whole-catalogue totals. Confirmed on a MiSTer Pi. Not yet covered: an MRA from another database on a beta core, such as Arcade Offset's Street Fighter III 3rd Strike hacks on Jotego's CPS3 core, becomes a local game that is not marked beta, so Beta off still shows it and its missing `jtbeta.zip` still counts.
- Count a broken main MRA as a problem in another version when a clean alternative is the version Start launches; such a game read "no problems found" under Filters -> ROM check.
- Tell apart a local game named like another game in the list. Midway's 1980 cocktail Space Invaders Part II (invad2ct), one of the MRA alternatives Update All installs, is a set of its own rather than a version of Taito's catalogue game, yet both MRAs give the same name, so the list showed two Space Invaders Part II entries, one of them "Not in the MisterZine catalogue" while the site lists that very name (asked on the MiSTer forum). Such a game now takes its MRA's `<version>` after the name, Space Invaders Part II (Midway, Cocktail), or else its maker and year, or else its set name; a stand-in keeps the catalogue's name, since it is that game. The header scan now reads `<version>`, so each card reads its MRA headers afresh once after updating. The User Guide says so, corrects its note that `_alternatives` files never become local games, and names the colours of the ROM check's list marks: yellow when MiSTer cannot load the version and Start refuses, dim lavender for a wrong ROM version the game usually runs with. Confirmed on a MiSTer Pi.
- Stop a file the card lists but cannot open from marking the card scan incomplete (reported on Discord). A DE10 card listed three old `_alternatives` MRAs that upstream has since renamed, and every open of them failed with "no such file or directory", so every scan and rescan said "Card scan incomplete" with nothing the player could do about it in MisterZine. That is damage on the card (Linux's exFAT readdir takes a name from its name entries without checking the stream entry's hash and length, which lookup requires), or a file deleted while the scan runs; either way MiSTer cannot load the file. Both scans now skip such an entry with the reason "listed in its folder, but the path no longer resolves", never cached, so a repaired card is read at once, and the card report names it under CARD SCAN as well as in its file list. Any other failure still makes the scan incomplete. The troubleshooting guide explains such entries and that a disk check on a PC may clear them.
- Report an `_alternatives` folder the scan cannot read as an incomplete card scan. A read error or a denied permission on `_Arcade/_alternatives`, on a database's own `_alternatives` folder or on `_Arcade` itself dropped every version inside without a notice or a log line; the scan problem now names the path. A folder that is not there is still simply none.
- Credits: Ben, Christopher Green, Ethan Dahlstrom, Infamous, Jeremy Zeleke, John Stromme, Lemonardo, Luke Boyce, Sky B, ThatsaVidyaGame and Wolfgang Wolfgang join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,388 rows, 2026-09-28).

## v1.1.5 — 2026-09-25

- Add blahm1d as a source. The site now tracks his database: Midway's Y, T, X and Wolf Unit boards (Smash T.V., Total Carnage, the Mortal Kombat games, NBA Jam, NBA Hangtime, Revolution X and more), Cruis'n USA, NARC, eleven Exidy 440 games, Gladiator, a bootleg of The Legend of Kage and Night Slashers, 38 games. They reach every version with the catalogue; this release adds the source to the generated tables. Its name, its `[blahm1d]` section and its db_url (`https://mister.blahm1d.com/db.json.zip`, the one tracked database not hosted on GitHub) let Installed only tell whether a card has it, where it used to leave his games visible on every card, and seven board names make Details read Midway Y Unit instead of Blahm1d_yunit. Confirmed on a DE10: with his database in place the 38 games show as current, and NARC (blahm1d) launched on his NARC core.
- Count the databases in Downloader's drop-in files for Installed only. Downloader also reads every `downloader_*.ini` beside `downloader.ini` and every `.ini` in a `downloader` folder there, and blahm1d publishes his database as `downloader_blahm1d.ini` to copy to the card root, so a card that installed it that way would have had his games hidden under Installed only while they sat on the card. The drop-ins are read in Downloader's order, dotfiles skipped and `[mister]` ignored; a `downloader.ini` without database sections still stands for MiSTer Distribution beside them, and a drop-in without any `downloader.ini` leaves nothing hidden. Confirmed on a DE10 with his file in place.
- Credits: Andrew Nolte, DecoyBacon, Leg E and The Shoe join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,348 rows, 2026-09-25).

## v1.1.4 — 2026-09-24

- Fill the width of a 50 Hz direct-video CRT. With `menu_pal=1` MiSTer runs the menu core at 288 lines and hands MisterZine a 640x288 framebuffer, and under direct video below 300 lines it scales that framebuffer with a separate whole-number factor per axis. The Fit rule chose a 384x288 canvas there, which fits the line only once, so the picture sat centred at 60% of the screen's width with black at both sides; a report from a DE10 on RGB SCART showed the mode. A direct-video mode from 240 to 300 lines now keeps its height and takes the widest canvas from 320 to 400 that MiSTer can multiply into the line: 320x288 at 50 Hz, doubled across, and the same 320x240 as before at 60 Hz. Full display follows the same rule on those modes. The INI summary in the log and in Send a report now includes `menu_pal`, and Troubleshooting names `menu_pal=0` as the workaround on earlier versions for a TV that holds 60 Hz. Confirmed on a MiSTer Pi at 50 Hz. Thanks to fandenivoldsk for reporting it.
- Show the main-menu entry only after Setup has run. The database no longer ships `MisterZine.mgl`, so a card whose files came from Downloader alone, such as one installed through MiSTer Companion, showed an entry that reloaded the menu core over a blank picture and read as a broken install. Setup already writes the entry, and the watcher now writes it when it starts as well, so an existing card keeps its entry after the update run removes the copy the database used to track. Troubleshooting says that a missing entry means Setup has not run, whichever installer put the files there.
- Credits: Alec Peden, Arthur Shingler, BaronAloha, Bob, Charles Dreiss, Christoph Helms, Christopher K Sands, fandenivoldsk, it290, J, kobiyashi, Mathieu HERVAIS, Nate, Nick Winn, phil harris, Random Hajile, Renaud Schweingruber, Tim Hendrix and Tom Quarterman join the Patreon supporters.
- Embedded catalogue snapshot refreshed (1,302 rows, 2026-09-24).

## v1.1.3 — 2026-09-23

- Mark a game in the list when its ROMs stop it, before anyone opens Details. The ROM check used to run only for the version selected in Details and again on Start, so a game with a broken ROM set showed the ordinary `+` card mark until the player got that far; ac3 asked on Discord for a mark in the list and a filter for games with ROM problems. After every card scan a background pass now runs the same check, one file at a time off the drawing loop, over every arcade game on the card and every version the card offers, and stores each answer where Details already reads it. The list shows `!` in place of the card mark when the version Start would launch has a problem: in the warning colour when MiSTer could not load it, greyed when it is a version mismatch the game may still run with. The mark follows the version chosen in Details. Alternates do not mark the list, since most cards hold a few clones with problems and the mark would mean nothing; Details prefixes such a version with `!` in the version picker and says "ROM problems in 2 of 12 versions" under the main line instead.
- Add Filters -> ROM check, after On the card: everything, problem in launch version, problem in any version, or no problems found, each with its count, and a line saying how far the background pass has got while it runs. The card report's per-game filter reasons name it like every other rule.
- The pass starts on a later tick than the scan that asked for it, rests 3 ms between files and repaints at most four times a second while answers change what the list shows. Measured on a MiSTer Pi with 3,163 files over eleven relaunches with injected presses: the pass takes 36-38 s, and scrolling during it paints in 8.7 ms on average against 8 ms afterwards, with the same slowest frame. The one 150-200 ms frame seen right after a card scan happens with the pass switched off as well: it is the repaint of the newly scanned row set, unchanged by this release. A single check that takes over 80 ms is logged (a few Atari and Universal sets with many inline parts take up to 800 ms).
- Credits: Wasabi joins the early adopters.
- Embedded catalogue snapshot refreshed (1,277 rows, 2026-09-23).

## v1.1.2 — 2026-09-22

- Offer every set of a game the card can play as a version of it, not only the ones in the `_alternatives` folders that run on the game's own core. The first card report, from a DE10, listed 47 files MiSTer's menu runs that MisterZine never offered: sets for another core that is on the card (Pleiads' own alternatives run on the Pleiads core while the catalogue plays the game on Phoenix; Shinobi, SDI and Tetris on System 16B beside the System 16A core; Lunar Lander on its own core beside Asteroids), and sets of the game's own core kept outside the `_alternatives` folders (Jungle Hunt beside Jungle King). A game that runs on the card now offers such a file when the file's own core is in `_Arcade/cores` too, labelled with that core in the version picker, and drops it the moment the core leaves. Belonging is strict and never decided by ROM zip names, because the catalogue's MAME families span different titles (Sprint 1 and 2, River Patrol and Silver Land, Gradius and Nemesis): the game whose set name it is owns a file outright, a parent or family claim counts only when every claimant is the same release (Black Heart in two implementations, Asteroids Deluxe in two colours), a claim spanning releases offers the file nowhere and the card report says so, and a family sibling never stands in for the exact game when that one cannot run. A game counts as running when the list shows it on the card, core and main MRA both, so a game whose main MRA is missing shows greyed and a copy that runs stands in for it. A file already offered by one implementation reaches the game's other implementations on other cores (Turtles in Time, Caveman Ninja, Crude Buster, Edward Randy, Vapor Trail between Coin-Op and the other databases). BIOS files are never versions. Two files of one name show their folder, and Details keeps the chosen version by its file, so a rescan that reorders the list never switches the choice and a version that has gone falls back to the main one. A stand-in that gives way hands its favorite and remembered version to the game that now offers its file, rather than to whichever catalogue row covers the set name on paper. On the DE10 the card gained 70 versions, each under its own game, and a Pleiads set chosen in Details launched on the Pleiads core.
- Add Send a report to Options -> Troubleshooting, so a game missing from a player's list can be looked into from a short code instead of a round of questions. It says what goes into the report and, on A, writes a plain-text description of the card: the app version, board, INI summary and display; the list's order and the filters in force; every local game and the filter rule hiding it, if any, taken from the same test the list uses; every game file that is not in the list with the reason (a folder the scan does not read, an unreadable file, a BIOS file, a file without a set name, a game whose core is not on the card, a set whose family spans several games); the card scan's totals; the card's layout (top level, the `_Arcade` tree with its MRA counts, every file in `_Arcade/cores`, the other core folders' counts, the arcade ROM folder MiSTer picks with its zip counts, and MisterZine's own folder); `settings.json`; and the last 300 log lines, with the query part of any web address and the value of anything named like a key removed. It holds no passwords, Wi-Fi details or Downloader database addresses and is capped at 256 KB. It is always saved on the card as `misterzine/report.txt`, then uploaded to `api.misterzine.fyi`, which answers with a four-character code drawn only from characters nothing else can be mistaken for (`34679ACEFHJKMNPRTWXY`); offline, or when the service turns it away, the screen says why and points at the card copy. Reports are stored privately, readable only by the developer, keep nothing about who sent them, and are deleted after 30 days. The site's privacy page describes it.
- List a stand-in right under the greyed catalogue row it replaces in every order but Favorites and Recents. A stand-in has no dates of its own, so in Build date, the order MisterZine opens in, it sank to the end of some 1,280 rows while the greyed row sat near the top, rather than beside it as the 1.1.1 notes said. The letter, year and manufacturer headers and the L/R jumps treat the stand-in as part of that row's group, so a stand-in named differently opens no header of its own and its missing date is not a "Date unknown" stop. Thanks to Mclaneinc for reporting it.
- Look inside the zips for the missing-ROM warning, the way MiSTer loads them, instead of only checking that each archive exists: a zip that lacked a file, or held another version of it, passed and launched into a black screen, a clone whose own zip was missing passed on its parent's, and a folder named like a zip counted although MiSTer cannot read one. Each part the MRA names is looked for in its zips in order, by checksum and then by name, and the warning names what to fix: Missing game ROM, Incomplete ROM and Unreadable ROM stop Start; Wrong ROM version only warns, and stops Start only when the ROM MiSTer assembles really fails its MRA's md5, rebuilt the way Main builds it (Galaxian (New Invasion) from HBMame plays although its part checksums are stale). Index-0 sections follow Main's order. A `mame` folder at the top of the SD card is reported for what it does: Main takes it before `games/mame` and then looks for every zip under `/mame` at the filesystem root, so no arcade game can load; the check says to move its contents into `games/mame`. Details no longer waits on the card while drawing: the check keeps its parsed MRAs and zip directories until the files change and repaints when an answer lands, and Start always checks afresh.
- Fill a 1440p or 4K screen instead of a stretched band across its middle. MiSTer sends any mode wider than 2048 pixels with HDMI pixel repetition, so 2560x1440 goes out as 1280x1440 and the display doubles every pixel, which MisterZine's framebuffer window did not know about. Where the hardware reports repetition, MisterZine now asks for a framebuffer twice the canvas height and writes each row twice; the canvas, text size and safe zone are unchanged. Repetition is read from the frame the scaler drives, with one probe only when the video mode could repeat, since a 720p display and a repeated 1440p one report the same framebuffer. Confirmed on a DE10 with a 4K monitor.
- Keep Full display's text at much the same size on every display. It used to take the largest canvas that divides the framebuffer exactly, so 720p and 1440p got 640x360 and text three quarters of 1080p's size or less; it now picks the canvas whose height lands nearest 270 rows: 426x240 on 720p and 1440p, 455x256 on 1366x768, 533x300 on 1600x900, 420x262 on 1680x1050. 1080p, 4K and every CRT mode keep their canvas. On 720p, the most common HDMI mode, the list now opens with fewer, larger rows.
- Credits lists gambleboyen among the early adopters.
- Refresh the embedded first-run catalogue snapshot (1276 rows, 2026-09-22).

## v1.1.1 — 2026-09-21

- Update MisterZine alone, without Update All: when the catalogue check finds a newer release, Options gains "Update MisterZine only" above the Update All row, which runs Downloader for the misterzine database by itself under the same supervisor, screen and restart offer. Update All brings the whole card along and can take many minutes for a two-megabyte app; this takes seconds and leaves everything else as it was. The run finds Downloader where Update All keeps it, under `Scripts/.config/downloader`, taking the card's launcher script when it has one and otherwise running that copy with the environment the script would have exported; a card with neither no longer shows the row at all, rather than offering a button that cannot work. A run carries the mode it was started in, so a MisterZine update no longer calls itself Update All.
- List a game the catalogue knows only through cores this card has not got when a file on the card does play it. Such a game's row is greyed and refuses to launch, and the card's own copy — another author's core, or one from a database the tracker does not follow — fell between that row and the rule that a game the catalogue names is never listed twice, so it was nowhere. It now appears beside the greyed row as a local game whose Details say the catalogue lists it only for cores that are not on this card. The core index decides it, so the row goes when the catalogue's own core arrives, handing over its favorite, chosen version and launch history.
- Turn the display from the list: holding Select and pressing Left or Right steps through monitor CW, horizontal and monitor CCW and saves the turn, so a screen that came up the wrong way round is righted where you notice it instead of three screens into Options. The held-Select legend gains the arrows and the notice names the new rotation, and says the once that the turn switched Follow INI rotation off.
- Reopen on the launched game whatever view starts. A launch now records the list order it was made from, and the return picks that view when the one the app opens in does not list the game: with Remember last view off the app starts in the Default view, which need not hold the game, and the row was left at the top with no explanation. A game the current filters hide is still not shown, and the log says so.
- Play the cabinet animation before a game only when Start is held: an unset Launch transition now means Hold Start, so a tap launches at once. Always stays the other choice and a saved preference is untouched.
- Credits lists the Patreon supporters, current and past, and reads the early adopters from the site file the app already fetches after each catalogue check, so a new name reaches every online device on its next check rather than waiting for a release. A device that has never been online keeps the embedded snapshot's list.
- Add kuzecores (kuzearcade) as a source, and let a new site source wire itself: the generator imports the site's feature sections and opt-in databases, the app derives its database table from them, a short chip comes from the display name when no hand-picked one exists, and CI fails when the generated tables are behind the public site.
- Document MiSTer's native Y/C output in Troubleshooting: the framebuffer MisterZine draws into reaches the analog pins only through the scaler path, so no MiSTer.ini setting shows it over S-Video or composite. A `[MisterZine]` section with `direct_video=1` gives it an RGB output while game cores keep Y/C; on a CRT through a Y/C adapter that shows MisterZine in black and white, confirmed on hardware.
- Open the README with the tour playing in the page and eleven screenshots reshot against the current app, aligned to the top of each gallery row.
- Refresh the embedded first-run catalogue snapshot (1274 rows, 2026-09-21).

## v1.1.0 — 2026-09-19

- Add local games: the card scan reads every `.mra` under `_Arcade` (except `_Organized`, and skipping BIOS files) that no catalogue release matches, builds a row from the MRA header (title, setname, year, manufacturer, core, ROM archive) and merges it into the dataset as a "Local" source with a "local" chip, deduplicated by setname. Details carries a note and the File line; the Filters Source section counts them; the scan log reports how many MRAs sit outside the catalogue's folders. Local rows carry no dates and stay out of the seen and since-visit bookkeeping, and the dataset's generation id is separate from the catalogue hash so a local change never looks like a catalogue update. Screenshots for local games come from images.misterzine.fyi, with remembered misses expiring. When the catalogue later lists a local game, its favorite, chosen version and recents move to the catalogue row. Local games join the screensaver's screenshot pool.
- Refuse to launch a game whose core is not on the card. Start on a greyed row whose MRA exists but whose core is missing handed the file to MiSTer, which sat on a load that never completed until the watcher gave up after 20 seconds. Such a game and its alternatives are now marked not launchable and the notice names the core.
- Play a launch animation before a game starts: a low-poly arcade cabinet loaded from an OBJ, with the game's screenshot texture-mapped onto its curved screen, approaches with a forward lean, turns once and fades to black; the screen stays black while the core loads. Frames render ahead on their own goroutine and are pushed one per vertical blank, holding 60 fps on the boards; the clock only guards against stalls. Vertical shots keep 3:4. Options -> Display -> Launch transition chooses Always or Hold Start (a tap launches at once, a held Start plays it) and A previews it from the row. A button released during the animation is no longer treated as held afterwards, and the screensaver waits while the animation and the core own the screen. Reopening after a game centres the page on the game that was launched.
- Add the Exit chord: Select+Start, or L+R+Select+Start, held one second inside a launched game leaves it for the MiSTer menu, as Reset in the OSD would, and Return after game brings MisterZine back. Off by default under Options -> Operation. The launcher polls the pads' key state through EVIOCGKEY, which Main's exclusive grab does not hide.
- Replace the in-list "last look" divider with a since-visit status row: the first line of every view counts what was added or updated since the previous visit over the enabled catalogue ("2 added, 1 updated since your last visit, yesterday", or that nothing was), and every row added or rebuilt since then shows a green date wherever it sorts. The divider only worked under the updated sort, and a build catalogued late under an old date pushed it below unchanged rows, which then read as news. The Updated view is named Build date. Mirrors the site's 2026-09-17 change.
- Mark Coin-Op Collection's Patreon-gated cores like Jotego's: the chip reads alpha or beta, and the Details line follows the feed's gate term (Jotego's jtbeta.zip, a Coin-Op licence key, or a generic key line). The user guide covers both sources.
- Add Slop Cores (TheJesusFish) to the source tables: site name, Slop chip, and an opt-in database for Installed only mode. A test now demands all three for every site source.
- Move the Options build, catalogue and Last checked lines from a fixed footer to greyed info rows after Quit MisterZine, so the list gains their room and the help box sits at the bottom of the body. They are not cursor stops. A catalogue check finishing while Options is open rebuilds the panel.
- Leave the Select+X art type chord out of the Text layout, which has no picture: X leaves the chord legend there and the press does nothing. Options keeps the row live, since the choice applies to the layouts you switch back to, and its hint names the exception.
- License the catalogue data under CC BY 4.0 terms plus a source neutrality condition (LICENSE-CATALOGUE), clarified for setup flows, disparagement and scope.
- Harness: `-local` scenarios with golden renders for local rows, `-launcher` starts with the main menu shortcut on so Open at boot, Return after game and Exit chord render live, and a launch cabinet preview script and frame benchmark. Seven stray root renders a mis-flagged run left in `out/` are dropped from the golden manifest.
- Refresh the embedded first-run catalogue snapshot (1242 rows, 2026-09-19).

## v1.0.41 — 2026-09-17

- Add the Text layout: the rows alone across the body with no pane, so titles get the full width in horizontal and tate shows more rows. Select+Y cycles List, Split, Picture and Text. A transition to or from Text slides the picture, its caption and the divider off the far edge and back in, clipped to the body.
- Restore Options -> List -> Layout as a value row beside Art type, with the four layouts drawn as diagrams in the help box and the chosen one framed.
- Move layout transitions at a constant speed instead of a cubic ease-out. At 320x240 with nearest-neighbour scaling the slow start and end moved regions by a pixel or less per frame, which read as jitter.
- Harness: `-motion` runs page and layout transitions on the scripted clock and the `frames` script command records them frame by frame; the layout preview exporter covers every layout.

## v1.0.40 — 2026-09-17

- Animate layout changes made with Select+Y in the main view, including the list and artwork regions and their divider, in both orientations. Keep the divider visible throughout each transition.
- Simplify Options: put Sources first in List and remove the Layout setting; Select+Y remains the way to change layouts.
- Rename Edit safe zone to Safe zone and mark rows that open another screen with an arrow: Views, Safe zone, Screensaver, Run Update All, Rescan card and Last Update All result.
- Indent Clear image cache and Last Update All result beneath their related options.

## v1.0.39 — 2026-09-16

- Smooth held list scrolling at 20 or 30 Hz with evenly spaced intermediate frames. Add a saved Smooth scrolling option below Scroll speed and animated comparisons; releasing finishes the current step without advancing the selection.
- Keep Options hints and previews at a fixed four-line height in both orientations, avoiding a layout jump when selecting Smooth scrolling.
- Add full-display HDMI layouts, apply picture changes live with framebuffer recovery, and improve widescreen artwork sizing and portrait captions.
- Offer to restart MisterZine after Update All replaces the running program.
- Add Penetron to the early-adopter credits.

- Order HDMI picture choices as Full display, 320x240 and Fit 4:3. New installations default to Full display; existing installations retain their saved picture mode.

- Make Options sections collapsible, with only Data expanded on startup. Match Filters' expansion arrows and controls, remember open sections during the session, and keep Troubleshooting, Credits and Quit outside the collapsible groups.

## v1.0.38 — 2026-09-15

- Remove the pause when navigating away from the Scroll speed and Hold delay previews in Options. Draw the new selection before leaving the animation loop.
- Prevent the screensaver from starting while Update All is active. Restart the normal idle countdown when the update finishes so its result stays visible first.
- Label the finished Update All screen's return action Back.

## v1.0.37 — 2026-09-15

- Restore missing arcade alternatives, including Galaga's Namco versions and hacks. Match explicit MAME game families and clone setnames from the catalogue, with installed MRA parent metadata as a fallback. Recognize directory-qualified HBMAME ZIP references while keeping the compatible-core requirement; shared BIOS files and folder names do not establish a game family. Thanks to ac3 for reporting the Galaga issue.
- Build the alternatives lookup during the background scan, preserve remembered launch paths, and discard results for an obsolete catalogue. Rebuild old alternative caches with parent metadata and notice in-place MRA changes. Read parent-only headers before large embedded ROM bodies.
- Clear routine data-age and checking text from the top bar. Options now shows the catalogue publication time and the last successful check this session, including checks that find no new data. Connection failures and app-update notices remain visible. Compact timestamps fit narrow displays; unknown times are labeled explicitly.
- Make screenshot fixtures independent of the host time zone and refresh the embedded catalogue snapshot.

## v1.0.36 — 2026-09-15

- Show missing arcade ROM archives in Details and check again before launching. Check every ROM section and the selected alternative, following MiSTer's storage search order. Archive contents remain unchecked. Launch logs now describe a request handed to MiSTer, rather than claiming the game loaded.

- Correct the MiSTercade/JAMMA setup instructions and log hint to use explicit arcade display timing, preventing rolling pictures on affected cabinets.

## v1.0.35 — 2026-09-15

- Fix: on a MiSTercade, choosing MisterZine flashed the cabinet monitor and returned to the menu. MiSTercade's shipped MiSTer.ini sets `direct_video=2`, Main's auto mode, which only switches direct video on when an HDMI DAC is attached; with nothing on HDMI the framebuffer stays there, so the cabinet never shows MisterZine or any other script. MisterZine treated 2 like 1 and kept quiet. It now counts only `vga_scaler=1` or `direct_video=1` as reaching the analog port, and with `direct_video=2` the first-run notice and the log warning name the cure: `vga_scaler=1` and `video_mode=320,240,60` under `[Menu]`, the section MiSTercade documents for seeing scripts. The troubleshooting guide has a JAMMA cabinets section with that configuration, confirmed on a MiSTercade v1, and the README points to it. Thanks to ctrain_1985 for reporting it.
- Refresh the embedded catalogue snapshot.

## v1.0.34 - 2026-09-14

- Allow the screensaver to start while the arcade-only welcome notice is open. Waking returns to the notice; a fresh hold of A dismisses it.

## v1.0.33 - 2026-09-14

- Start with an arcade-only catalogue. Options > List > Show non-arcade cores restores console, computer and other cores; hidden favorites are kept. Upgrades explain the new default once; hold A for two seconds to dismiss, with a progress indicator beside the legend. Filters show Stable/Beta directly, and catalogue counts and refresh announcements follow the enabled catalogue. Clear all filters leaves the preference alone; Update All keeps its normal scope.

- Legends in Filters, Views, the main list, Details and the updater log now follow the available actions, including disabled rows, empty lists and scrolling boundaries.

- Hide deprecated cores by default, with a remembered Options toggle to show them.
- Add a dissolving startup logo and page transitions, with a remembered Page transitions switch in Options.
- Keep Details scrolling paced to display refresh and within the frame budget.
- Animate gentle light waves in the lettering background. Thank retrofan01 in the early adopters credits.

## v1.0.32 — 2026-09-14

- Options previews now live inside the existing hint box. Layout shows three diagrams; Title font shows the three fonts. Scroll speed and Hold delay show a selection moving over fixed game names, with three rows horizontally and four in tate. Animation follows display frames, matching held-button scrolling.
- Remember last view is now a child of Views. Turn it off to choose a Default view from the enabled views, used each time MisterZine starts, including after a game. Changing these settings leaves the current view alone.
- Add a dim screensaver that keeps the current screen visible at 33% or 66% brightness. Screensaver Enabled is separate from its saved delay; brightness choices use filled indicators.
- Recognize the theypsilon unofficial distribution source, including Nemesis in the bundled catalogue.
- Shorten the list option labels to Art type and Layout. Thank ac3 and Fallon in the early adopters credits.

## v1.0.31 — 2026-09-14

- Highlight List layout in Options to compare diagrams of List, Split and Picture side by side. The previews follow horizontal or tate orientation, with list lines, an artwork rectangle and colored metadata lines. Left/Right changes the layout and selection border; moving to another option closes the previews.

## v1.0.30 — 2026-09-14

- Screensaver settings now have their own Options subpage, with an immediate Preview.
- Screenshot filters combine games on the card, current rotation, favorites and original resolution. They are independent of list filters and appear only with Screenshots selected, alongside Brightness and Info. Switching styles keeps their values.
- With no matching screenshots, lettering runs instead; Preview explains the empty selection.
- Button hints in Filters and while holding Select follow A, B, X, Y order.

## v1.0.29 — 2026-09-14

- Fix: games whose core file carries a longer name than their MRA says
  read as not found on the card although they were installed and launched
  fine (issues misterzine#9 and #10: Black Heart, Captain America and The
  Avengers, Double Wings, Diet Go Go, Mania Challenge, Mat Mania, Thunder
  Dragon and Zero Wing from the Coin-Op Collection, which ships
  `blkheart_mister_20260909.rbf` for `<rbf>blkheart</rbf>`). MiSTer's MRA
  loader resolves that by prefix, accepting any rbf whose filename starts
  with the tag followed by `_` or `.`, also behind `Arcade-`, the greatest
  filename winning when several match; the scan only tried the exact,
  date-stripped and `arcade-` names. The scan now applies MiSTer's rule as
  its last fallback, after the attempts that matched before, so every row
  that matched keeps its file; a name without the separator (`tdrago` for
  `tdragon_mister`) still does not match. The launch path resolves through
  the same lookup. The launch picker's alternatives treat two core names as
  the same core when one is the other followed by `_`, with or without the
  `arcade-` prefix and their own date suffixes, so a row that says
  `blkheart_mister` (what the catalogue now exports for those games) lists
  the alternative MRAs that say `blkheart`, and a cached catalogue that
  still says `blkheart` lists MRAs that say `blkheart_mister`. The guide's
  card status section says how a core file is matched.
- The latest-update view's last-look line follows the dates instead of a
  200-row window: it sits after the last unseen row dated on or after the
  newest stamp the baseline holds, so a core catalogued late under an old
  date keeps its own unseen mark but never drags the line down, and the line
  sits on top reading Nothing new since your last look only when a scan of
  the whole view finds nothing unseen, shortening to the age alone or to
  Nothing new where the list is too narrow for the sentence. No changes in
  top 200 and No changes in this view are gone.
- ItsDanik joins the early adopters in Credits.

## v1.0.28 — 2026-09-13

- The screenshots screensaver types what the main view's pane says about the
  game onto its shot instead of cutting the title onto a tab. Once a shot
  has wiped in, the title on one line in the shot's hue (cut short with
  an ellipsis when it is too long for the width, where the pane wraps it
  over two), the card answer, the kind, the core, the year and maker, the
  rotation, players and controls and the badges appear a character a
  frame with a fifth of a second's beat at each line end, in a bottom
  corner of the safe zone, the other corner at each shot with a little
  wander, each line on an opaque black strip that reaches only as far as
  its letters have been typed plus the cursor's cell, behind an underline
  cursor a cell wide that is solid while it types and blinks once a
  second once the block is complete. A wipe hides the caption and a wipe
  turned back by a hold brings it back where it was. The hold's line and
  the not-on-the-card word sit under the block on the same black, and the
  caption dims and comes up with the shot as the tab did. The pane's line
  list is shared with the main view, so the two say the same things.
- Options -> Screensaver info, with the screenshots only: full (default)
  types the pane's lines, title only types just the title, none leaves
  the picture alone. Holding Start still brings the picture up and fills
  its line whichever is set, and with none it puts the title up whole for
  the hold, so the hold always shows what it is about to play. The choice
  is saved as screensaver_info; any other word reads as full.
- L and R jump between the Options sections as they do between the list's
  letters and the Filters headings: to the first row of the previous or
  next section (Data, List, Display, Controls, Operation), from inside a
  section back to the previous one, stopping at either end. Keyboard Home
  and End still go to the first and last row. The Filters jump and this
  one are one routine, landing on the heading there and on the first row
  here since the Options headings are not selectable.
- The lettering screensaver's whole frame is posterised to three bits a channel
  and dithered in a 4x4 Bayer cell, the sharp first picture, the blur
  levels, the fade and the glints alike, so the pattern reads as a display
  with few colours instead of hiding in the last bit. The quantiser
  scales to the steps so a cell averages to the value it stands for,
  folds the shade into its one multiply and mixes two blur levels with
  one more, so a fade frame writes the screen in 13 ms on the boards
  against 17 before: a divide by 255 and a second multiply on the same
  chain had cost them 15 ms a frame. The tuner gains Bits and Cell, and a
  benchmark of the ground write runs on a board from the cross-compiled
  test binary.
- Options names its rows in full and steps the dependent ones in:
  Screensaver delay, Screensaver style and Screensaver brightness replace
  the truncated Saver rows, Main menu launcher becomes Main menu shortcut,
  and Rotation, the screensaver rows, Open at boot and Return after game
  sit a step in behind a branch mark as children of the row above, the
  mark in the section headings' grey with the name in the row's own
  colour so it reads as structure. A child whose full name does not fit
  at the widest tate safe zone falls back to Style, Brightness or Info
  behind the mark instead of losing its tail.
- The Options legend follows the row under the cursor instead of always
  reading Change, A Open, B Back: a choice row names the arrow that can
  still move, both in the middle and one at either end; a row A acts on
  says what A does there (Preview on the screensaver rows, Open on Views,
  Last update result, Troubleshooting and Credits, Edit on the safe zone,
  Run on the update, Refresh, Rescan, Clear and Quit); a greyed row leaves
  only Back.

## v1.0.27 — 2026-09-13

- Options -> Saver style chooses what the screensaver shows. Lettering
  (default) is the MISTERZINE sweep. Screenshots shows one arcade game's
  gameplay shot after another, every arcade game in the catalogue in a
  shuffled cycle, each new one wiping in from the side behind a soft
  dithered edge that wanders and changes shape as it goes, with the
  game's title on a black tab that moves from corner to corner in the
  shot's own hue. Only the gameplay shot is used: not the title screens,
  and not the third slot, which is often a game-over screen. Online, a
  shot the card lacks is downloaded when its turn comes; offline, only
  the shots on the card show, and with nothing to show at all the
  lettering runs. Start held for two seconds on a shot plays that game:
  the picture comes up to full brightness with a line filling under the
  title, and a hold let go early fades it back to half brightness. A hold
  that catches a wipe half way turns the wipe back, so the shot you were
  looking at is the one that plays and the incoming one waits its turn.
  A game not on the card only says so. Every other button wakes. The
  title tab, its hold line and the not-on-the-card word are drawn at the
  shot's brightness, so a half-bright shot carries a half-bright title
  and the hold brings both up together.
- Options -> Saver brightness, with the screenshots only: half (default)
  shows the shots at half brightness, kinder to a CRT, and the Start hold
  brings one up to full; full shows them at full brightness throughout.
- Options -> OK button: which face button confirms, per pad. MiSTer's
  define buttons screen ends by asking which pad button is MENU OK and
  which MENU BACK, and stores both in the pad's map file (slot 23,
  SYS_BTN_MENU_FUNC, back in the high half and OK in the low half). Auto
  from MiSTer (default) follows it: on a pad whose MENU OK is the button
  defined as B, B confirms and A goes back, Enter and back trading places
  as the event arrives, and the legends name the buttons that way round
  (the label sets apply after the swap, so an Xbox-lettered pad defined
  by position reads "A Open"). MENU OK unset, on A, or on any other
  button leaves A confirming, and the hint says which it saw; one button
  chosen for both counts as unset. A or B overrides it for one pad, kept
  in settings.json under ok_buttons by the pad's vendor and product as in
  MiSTer's map file name, so two pads of one model share it. The row
  shows and edits the pad that last pressed a button, or the only defined
  pad connected when none has (a pad that is several event nodes with one
  name, as the Xbox 360 pad is, counts once), and it is muted with the
  reason before any pad has pressed, for a pad that comes through
  MiSTer's translation, and for a pad whose A and B are the same button,
  which has no back button and is called out in the pad tester too. The
  pad tester names each pad's OK button and where it came from, and the
  input log line prints each pad's MENU OK and BACK choice.
- A pad MiSTer has not defined is held and read directly when it reports
  the standard Linux gamepad layout, as nearly every pad does, instead of
  staying with Main, whose default menu button opened its OSD and took
  the screen from the app, which then left at once; and while any held
  pad was connected such a pad's face buttons were dropped altogether.
  By position, the right button is A, the bottom B, the top X and the
  left Y, the shoulders L and R, Select and Start themselves, the home or
  guide button is Menu with the tap and hold behaviour, and the hat or the
  d-pad buttons and the left stick move. The bottom button is its OK, as
  in Main's own default, so Auto from Linux (B) confirms with it until
  the pad is defined in MiSTer, which always wins. A pad without the face
  buttons (joystick-class codes) gives up Start alone as before, and a
  virtual device is never held: the Zaparoo pad claims a USB bus type, so
  a virtual device is told by its empty physical path, where a real pad
  reports its USB port or Bluetooth address.
- Options is in five sections. Controls, before Operation, holds Button
  labels, OK button, Menu button, Scroll speed and Hold delay, so the rows
  changed with the pad in hand sit together above the rarely touched
  ones. Each section heading carries a one-cell mark and a rule to the
  right instead of a colon, as the list's group markers: a diskette for
  Data, stacked lines for List, a monitor on a stand for Display, an
  arcade stick for Controls and two sliders for Operation, five pixels
  wide and seven tall on the baseline in every font. Credits and Filters
  headings are unchanged.
- Credits: shad00m and washaa join the early adopters.

## v1.0.26 — 2026-09-13

- Fix: a stop signal that arrived while the screensaver was up was not
  acted on until a key woke it (v1.0.25). The screensaver's frame loop,
  new in v1.0.25, served keys, downloads, scans and the debug API between
  frames but not the process signals, so a SIGTERM from an updater, a
  reboot or a shutdown sat in its channel. The loop now hands a signal
  back to the main loop, which stops the app as before.

## v1.0.25 — 2026-09-13

- The screensaver blurs and dims the picture into a soft glow instead of
  cutting to a dark copy of it. The fade takes a second and climbs through
  four blur levels that a background worker computes from the picture
  frozen at the first saver frame, each level with a larger radius and
  more bloom, so the picture softens progressively rather than crossing
  from sharp to blurred; a slow board waits for a level rather than
  jumping. A key runs the fade back in a quarter of a second, lettering
  gone at once, and only then repaints the screen. The light parts bloom:
  channels above a knee of 171 are raised six times their excess in
  16-bit channels, so nothing clamps before the blur spreads them, and the
  blurred picture shows at 57%. The levels keep eight bits of fraction
  and a static 8x8 ordered dither at the final write stops the dark
  gradients banding on a CRT. The look was chosen on a CRT through a
  debug endpoint (POST /api/saver, docs/DEVELOPMENT.md). One level costs
  the boards a couple of hundred milliseconds, so the picture under the
  saver stays frozen until a wake; Update All and downloads carry on
  behind it.
- The saver's word repeats edge to edge once it is in, the seam an
  ordinary letter gap (the letters carry their own side bearings), instead
  of leaving the screen before entering again.
- Fix: the saver's scroll hitched every couple of seconds. Measured on
  both boards over a minute, the lettering never skipped a column, but
  the 30 fps timer that paced the frames was not locked to the 60 Hz
  picture, and 46 frames a minute missed their vertical blank: one shown
  for three refreshes, the next for one. The saver is now paced by the
  blank itself, a frame every second blank and copied at the blank, with
  the lettering moving one pixel per frame by count; after the change 2
  frames a minute miss, at the start of the fade while the worker runs.
  Keys, the debug API, downloads and scans are served between frames.
  The debug state reports the cadence between presents and the saver's
  frame counts.
- Legends in Title Case ("A Details  B Options  X Filters  Y View") with
  "Select +" at the end of the list bar as a reminder of the Select
  chords (Select in the button colour, the plus muted). In tate the bar
  reads "A Open  B Opt.  X Filt.  Y View  Select +". Chunks close up to
  one space before any is dropped when the safe zone leaves no room.
- Manufacturer replaces Maker everywhere on screen: the view name, the
  top bar, the group headers ("Unknown manufacturer"), the Views page and
  the guide; Details labels the credit "Mfr" to keep its column. The
  saved view name in settings is unchanged.
- Contact bounce: a press that follows the same key's release by under
  25 ms is dropped. Worn arcade microswitches deliver a second press 2 to
  8 ms after the release, and the quickest deliberate double tap is
  several times longer. Only the press side is guarded, so nothing waits;
  a bounce during a hold ends the hold, which costs one repeat delay.
- A held Backspace erases a search at 60 ms a step after the Hold delay,
  instead of 200 ms a step after a fixed half second.
- The Options -> Screensaver help mentions the blur.

## v1.0.24 — 2026-09-13

- Fix: turning the last view back on in Options -> Views (Recents,
  typically) did not survive a restart. An empty "views off" set was
  saved as null, which the next start read as a settings file from
  before the Views page and switched Recents off again. Every view on now
  stays on.
- Select + A on the list stars or unstars the game under the cursor, with
  the same notices as Y in Details; in the Favorites view an unstarred
  row drops out and the cursor moves to its neighbour. While Select is
  held only the three chords act (Y layout, X shots, A favorite): nothing
  moves, opens or launches until it is released.
- The pad's Menu button: a tap opens or closes Options as you let go. A
  hold shows "keep holding to quit MisterZine" after 300 ms and leaves
  the screen alone from then on; letting go early does nothing. While the
  hint is up, the line under the top bar fills green from left to right,
  reaching the far edge at the two-second quit. The B holds that cancel
  Update All and leave the pad tester fill the same line from the press,
  and the Update All message drops its whole-second countdown.
- Pressing X on the Filters screen returns to the list, as B does.
  Expanding and collapsing a decade's years stays on Right and Left.
- Options copy: "Remember sort order" is "Remember last view", "Canvas" is
  "HDMI picture" (it changes nothing on CRT modes, 720p or 1440p), the
  Menu button choice reads "quit MisterZine" and the hold notice and pad
  tester say quit too. Credits sits above Quit MisterZine, the last row,
  and neither carries a hint. The Main menu launcher hint no longer
  claims Setup is needed to restore the entry: turning the option back on
  does that, and Scripts -> MisterZine-Run opens MisterZine while it is
  off. The Return after game, HDMI picture, Button labels and Screensaver
  hints were too long for the help box on a 320x240 tate screen with a
  15 px safe zone and now fit; a test keeps every hint inside the box.
- Credits: Porieux joins the early adopters.

## v1.0.23 — 2026-09-13

- The A-Z and Year views gain header lines like Maker: a line before every
  letter and every release year, numbers and symbols first under "0-9 and
  symbols" and the unknown years last under "Year unknown". L/R jump from
  group to group with the row centred under its header and no status
  notice, and a group whose header has scrolled off keeps its name pinned
  on the top line until its last row is gone. The Year view drops its date
  column, since the header names the year: the title takes the room and
  the card status glyph stays at the right.
- rmCores (rmonic79) is a known source: the list, Details and Filters name
  it rmCores instead of the raw id, Options -> Sources: installed only can
  hide it when the card's downloader.ini has no `[rmonic79/rmcores]`
  section, and Details explains under Source that the rm build adds CRT
  Adjust and V-Size on the analog output and a pause overlay to a game the
  MiSTer Distribution also ships.
- Alternatives are read from the `_alternatives` folder inside a database's
  own folder as well as from `_Arcade/_alternatives`, so the MeatCores and
  rmCores alternatives reach the Details version selector. A database that
  keeps to that layout is covered without being named.
- Options -> Credits: a page naming the developer, the projects MisterZine
  is built on and, under Special thanks, the early adopters who tested it
  and sent feedback.
- The Views page loses its top line, and pressing A on the greyed last view
  says "Keep at least one view on" instead of doing nothing.
- The embedded first-run catalogue is refreshed to the 2026-09-12 feed.

## v1.0.22 — 2026-09-12

- A Maker view joins the Y cycle after A-Z: the games grouped by
  manufacturer under header lines, makers A-Z with titles A-Z under each,
  the original year in the date column and Unknown maker last. L/R jump from
  maker to maker with the row centred, and a maker whose header has scrolled
  off keeps its name pinned on the top line until its last row is gone.
  Spellings are merged: a credit counts under the first company named and
  corporate or regional suffixes are ignored, so Taito Corporation Japan
  sits under Taito and Data East USA under Data East; Details still shows
  the full credit.
- Options -> Views replaces the Recents view switch: a checkbox page that
  chooses which of the seven views Y cycles through. Everything is on except
  Recents by default, the last view on cannot be turned off, and turning off
  the view you are in moves the list to the next one. The choice is saved as
  `views_off` in settings.json; an existing Recents view setting carries
  over.
- With Options -> Menu button set to Options, holding the pad's Menu button
  for two seconds leaves MisterZine, so the way out is always there without
  changing the setting. A hint appears after half a second and releasing
  earlier stays; the short press still opens or closes Options at once.
- Closing Options with B or the Menu button returns to the screen it was
  opened over: the list, Details, the artwork, or Filters with its browsing
  state kept, also after a trip through Troubleshooting or a scan.

## v1.0.21 — 2026-09-12

- A `[MisterZine]` section in MiSTer.ini, placed below `[Menu]`, changes
  `direct_video`, `vga_scaler` and `osd_rotate` only while MisterZine is open,
  because Main applies sections named after the MGL's setname as well as the
  core's own name. That lets an HDMI display keep the menu, terminal and
  Update All while the CRT shows MisterZine alone. Follow INI rotation and
  the CRT-only warning now read that section the way Main does, in file
  order, instead of `[Menu]` alone; the first-run notice names both sections.
  Troubleshooting documents the layout, the ordering rule and that the
  Scripts entries keep the `[Menu]` output.

## v1.0.20 — 2026-09-12

- Degauss, installed as MiSTer's `main=` frontend, takes over every load of
  the menu core, MisterZine's menu entry included: choosing MisterZine
  brought up Degauss and left the launcher waiting for a console it could
  never get until the next reboot. The launcher now closes Degauss for the
  MisterZine session and the usual menu restore brings it back when
  MisterZine exits; Return after game and Open at boot work the same way.
- The launcher's console switch waits at most two seconds and reports the
  failure instead of waiting for the rest of the boot.
- Scripts gains MisterZine-Run, which opens MisterZine from a Scripts list
  (Degauss lists Scripts, not MisterZine's menu entry); the frontend returns
  when MisterZine quits. Opened that way, leave through Options -> Quit
  MisterZine or the pad's Menu button, as keyboard F12 stays with the Scripts
  session.

## v1.0.19 — 2026-09-12

- An alternative MRA that holds no readable header (empty, cut short, no
  `<rbf>`) no longer marks the card scan incomplete: it is skipped, named in
  the log once, and counted on every scan. MRAs with `--` inside a comment
  (Seibu SPI sets) are now read. "Card scan incomplete" is kept for a folder
  or file that could not be read, and the result screen then keeps its
  totals with the problem under them. watch.log rotates at 1 MiB like
  log.txt.

## v1.0.18 — 2026-09-12

- Options -> Canvas, fit display by default: where MiSTer's integer scaling
  of a 320x240 picture leaves bars above and below, the picture is sized to
  fill the screen height instead: 360x270 on 1080p, 340x256 on 1024x768,
  400x300 on 1600x900. Text keeps its size and the list gains rows. CRT
  modes, 720p and 1440p already fit and stay 320x240; 320x240 keeps the
  classic size on every display. Applies when MisterZine next starts.
- A pad defined in MiSTer whose A and B MisterZine can read is held while
  MisterZine runs, so MiSTer sees nothing from it, and the button defined as
  MiSTer's menu (OSD) button becomes MisterZine's Menu button: Options from
  any screen by default, or leave to the MiSTer menu (Options -> Menu
  button). A pad whose A or B cannot be read here stays on MiSTer's
  translation, as before v1.0.17, so a partial definition can no longer
  lose its back button. Keyboard F12 and the board's button still leave.
- Hold Select on the list: Y cycles List layout, X switches List shots; the
  legend names the chords while Select is held.
- The main list legend reads A B X Y; the pad tester shows the Menu button
  and whether a pad is held.

## v1.0.17 — 2026-09-12

- A pad defined in the MiSTer menu is read by MisterZine directly, slot by
  slot: D-pad, A B X Y, L R, Start and the menu stick, with trigger and
  stick edges counted as MiSTer counts them. The button you defined as A is
  A here whichever buttons you gave the MiSTer menu's own OK and back, and
  each pad follows its own definition, so two pads defined differently work
  side by side. A pad never defined in MiSTer keeps working through MiSTer's
  translation while no defined pad is connected.
- Options -> Button labels: how the legends name the face buttons, in
  MiSTer's A B X Y order: A B X Y (default), B A Y X for an Xbox-lettered
  pad mapped by position, PlayStation symbols by position, or 1 2 3 4 in
  MiSTer's define order. Only the names change.
- Troubleshooting -> Test pad buttons: lists every pad being read with the
  raw code in each MiSTer slot and where it came from, then shows each press
  as it happens: which pad, which button or axis, which slot, what MisterZine
  does with it, and the gap since the previous press. Hold B for two seconds
  to leave.

## v1.0.16 — 2026-09-12

- Options -> Return after game (off by default): when a game started from
  MisterZine exits to the MiSTer menu (Reset or Exit in the OSD), the menu
  launcher picks the MisterZine entry again and the list opens on that game.
  Games started from the MiSTer menu itself, and leaving MisterZine with the
  pad's Menu button, do not bring it back. Needs the Main menu launcher.
- Options -> Open at boot (off by default): once the MiSTer menu is up after
  a power-on or reboot, the launcher picks the MisterZine entry for you. A
  bootcore in the INI takes precedence. Needs the Main menu launcher.
- Each list order is sorted once per loaded catalogue and reused, and the
  Year order no longer re-parses years while sorting, so Y presses, search
  keystrokes and card-status updates skip the 6-20 ms sort on the ARM core.

## v1.0.15 — 2026-09-12

- Options -> Recents view (off by default): on adds Recents to the Y cycle
  after Favorites, listing the games launched from MisterZine, latest launch
  first, each once, with the launch date in the date column and L/R jumping
  between launch months. Every launch from the list, Details or the artwork
  view is recorded in state.json (up to 100) whether the view is on or off;
  MiSTer's own recent lists are untouched.
- Options -> List layout: list (default), split (a pane under half the
  screen wide with a bigger picture and shorter rows) or picture (the
  picture across the screen with a few full-width rows: above them in
  horizontal, with the details beside it; below them in tate). A vertical
  shot keeps its shape with the details beside it when there is room.
- B reopens Options on the row it was closed from, the way the list keeps
  its row between visits; the first visit still starts at the top.

## v1.0.14 — 2026-09-11

- Options -> Sources: all (default) or installed only, which shows games only
  from the databases in the card's downloader.ini, read at every card scan,
  so sources you never enabled (Coin-Op, Meathax, Jotego) leave the list,
  search, Favorites, the release count and the Filters panel. Without a
  downloader.ini nothing is hidden and the help text says so.
- Options is regrouped as Data (Refresh data now, Run Update All, Last update
  result, Rescan card, Prefetch shots, Clear image cache), List (Sources,
  Filter by rotation, Remember sort order, Title font, List shots, Date
  format), Display (rotation, screensaver, safe zone) and Operation (scroll
  speed, hold delay, the launcher, Troubleshooting, Quit).

## v1.0.13 — 2026-09-11

- List titles are drawn in a narrow font (scientifica, SIL Open Font License)
  with proportional spacing, so a row fits about a third more of a title. The
  default, "narrow tall", is that font made one pixel taller to match the body
  font's capital and lowercase heights; Options -> Title font also offers the
  original "narrow" face and "normal", the body font. The status and date
  columns use the narrow font at the titles' height.
- Patreon beta cores carry a yellow β after their title in the list, and the
  pane's "beta" chip is yellow to match the details page.
- Options -> Date format chooses how list dates read: MM-DD (default), DD-MM,
  Mon D, D Mon or YYMMDD. Rows from earlier years still show the year alone,
  except YYMMDD, which always carries the full date.
- Options -> List shots chooses whether the pane thumbnail is a gameplay shot
  (default) or the title screen.
- The version chosen in Details is remembered per game, across restarts:
  Details opens on it next time and Start launches it from the list and from
  artwork. Choosing the main version again forgets the choice; an alternative
  no longer on the card falls back to the main version.
- A Details version name too long for its line scrolls back and forth by the
  pixel, pausing briefly at each end, so alternatives that share a long prefix
  can be told apart.
- Details swaps its keys: Left/Right choose the version and Up/Down page the
  information, which now slides by the pixel (two pixels a frame) instead of
  jumping. The information scrollbar is a green thumb alone, like the list's.
- Left/Right in the main list move a screen of rows at a time and keep the
  selected row centered, the same as stepping.
- Options values start at the half mark of the list rather than two thirds.
- The top bar names the order as core updated, MiSTer debut, original year,
  A-Z or Favorites A-Z (favorites are alphabetical).
- A Year sort order, after Debut in the Y cycle: newest original release year
  first, titles alphabetical within a year, unknown years last; L/R jump
  between years and the date column shows the year.
- Options is grouped under grey Data:, Display: and Operation: headings, with
  half-height gaps between the groups (Filters' blank rows are half height too). The list scrolls with the selected row
  kept near the center, like the main list and Filters, and the edge arrows
  show only while entries are actually out of view.
- Filters: Type > Arcade opens into Stable and Beta children, like a decade
  into years, so the Patreon beta cores can be hidden or shown alone.
- The Details information slide is three times faster (six pixels a frame),
  and the legend mentions Left/Right only when a game has more than one
  version and Up/Down only when the information scrolls.
- Filters: A on a section heading opens or closes it, like Left/Right; the
  legend says so while a heading is selected. Headings no longer toggle every
  value of their section (Y only/all still does).
- Filters always lists Clear all filters at the top, greyed out until a filter
  is active, with a blank line below it; the page opens on the first heading
  while the row is greyed out, and pressing it moves on to the first heading.
- Options: the list is unframed and the help text framed instead, with the
  build version and catalogue date in grey just above the hint bar. Values
  line up in one column at the two-thirds mark where the labels allow (the
  narrow tate layout keeps them right-aligned). A small arrow at the right
  edge of the top or bottom row shows when more entries sit above or below,
  in Options and Filters alike.

## v1.0.12 — 2026-09-11

- The screensaver letters are now traced from Figtree Black (SIL Open Font
  License; only the outlines ship) instead of hand-drawn block capitals, with
  a generator script for re-tracing from any font.
- Three more glints on the screensaver outline: a faded green one that the
  left-facing edges meet twice and a gray one for the right-facing edges, both
  dim and fast, running against their face's main glint for depth. The lime
  glint stands more upright, so it travels faster, and is slightly dimmer.

## v1.0.11 — 2026-09-11

- Follow INI rotation reads the MiSTer INI that is actually active: the main
  MiSTer.ini or the alternative `MiSTer_*.ini` selected in the MiSTer OSD,
  resolved the same way Main resolves it. Previously only MiSTer.ini was read,
  so an `osd_rotate` set in an alternative INI was ignored.
- Options orders the rotation rows as Follow INI rotation, Rotation, then the
  filter. Rotation is greyed out and locked while following is on, and becomes
  the saved manual choice once following is off.
- “Filter by INI rotation” is now “Filter by current rotation”: it follows the
  interface's orientation whatever set it, INI or manual, and updates as soon as
  the rotation changes. The saved setting carries over.

## v1.0.10 — 2026-09-11

- The screensaver lettering carries a one-pixel chrome edge. Two still lights
  stand on the screen, violet for left-facing edges and lime for right-facing
  ones; as the letters scroll through them the outline glints, sliding along
  each edge with the lettering's own motion, and stays black elsewhere.

## v1.0.9 — 2026-09-11

- Card status compares against the shipped core build itself (the catalogue's
  new build date and checksum fields) instead of the catalogue's last-updated
  date, so an MRA-only fix or a date rollover no longer shows a current core
  as an older build.
- Undated cores such as Jotego's are matched by checksum, using the Update All
  record on the card. A match shows as current; a mismatch shows as “older
  build likely” and counts with older builds in the card summary and filters.
- Arcade games only match cores in `_Arcade/cores` and system entries only
  their own folders, so a core name shared between the two (Astrocade) no
  longer reports the wrong file.

## v1.0.8 — 2026-09-11

- Filter arcade games by original release year or decade. Expand decades into
  individual years; A toggles and Y selects only/all. Choices are saved.
- Filters opens with only active sections expanded. Disclosure arrows show
  open/closed sections and decades; an asterisk marks non-default filters.
- Left/Right collapses/expands filter sections and decades; L/R jumps between
  sections. X also toggles decade expansion.
- Main-list and Filters row scrolling follows the selection near the center,
  stopping at the top and bottom. Letter/month jumps retain top alignment.
- Clearer filter styling and control hints, with a neutral selected-row color.
  Removed redundant navigation hints and the separate Favorites filter section;
  Favorites mode still supports all other filters. Existing Favorites-only
  filter settings migrate to the Favorites main-view mode.

## v1.0.7 — 2026-09-11

- Optional strict INI rotation filter: show only known matching orientations,
  excluding unknown and opposite orientations, including in Favorites. Defaults
  off; turning it off restores manual filters. Independent of UI rotation.

- Follow MiSTer.ini rotation at every startup by default, with an Options toggle.
  Manual session rotation remains available; turning following off retains it.
- Y toggles isolation of the highlighted filter value within its section,
  enabling every value in that section on a second press. The legend
  advertises the shortcut. A retains individual toggling.
- Last-look messages distinguish an unchanged top-200 window from an unchanged
  complete view, instead of claiming nothing new across the whole catalogue.

## v1.0.6 — 2026-09-10

- Quiet automatic card scans; manual Rescan opens a readable result screen.
  Card-status filters show catalogue-wide counts. Scan failures retain a banner.
- Main view quietly indicates when a newer stable MisterZine app is available;
  Options identifies the version and offers Update All. Reopen after updating.
- Favorites is a fourth main-view mode after Alphabetical, with alphabetical
  ordering, held letter jumps, search/filter support and saved view restoration.

## v1.0.5 — 2026-09-10

- Remember the last selected sort order by default. Options -> Remember sort
  order can restore the previous behavior of starting each visit with latest updates.
- Hold Up/Down or L/R to scroll/page the Update All log using the configured
  hold delay and scroll speed, including saved results.
- Start launches the selected version from full-screen artwork. Launch failures
  appear over the picture.
- L/R jumps between letters in alphabetical order, using the current search and
  filters. Each jump puts the letter's first title at the top of the view in both
  directions, including short groups at the end of the list.
- L/R jumps between months in latest-update and MiSTer-debut order. Empty months
  are skipped and the selected month/year is shown briefly. Home/End retains
  first/last jumps in every sort order.
- Holding L/R repeats letter/month jumps with the same hold delay and scroll
  speed as Up/Down row scrolling.
- Refreshed the bundled catalogue for offline first use.

## v1.0.4 — 2026-09-10

- Fixed launching with arcade USB encoders whose Start button uses a different
  Linux button code. Start now follows the controller's saved global MiSTer
  assignment; the standard Linux Start button remains the fallback without a map.
- Added Options -> Troubleshooting with a guided Start-button test. It detects
  raw controller signals even from devices the normal input reader skips, and
  freezes a paged result with device IDs, button codes and press/release counts.
- Added an A/Enter launch test for the highlighted game's main version, with
  saved failure details and a clear distinction between sending a launch command
  and confirming that the game started.
- Troubleshooting results survive restarting and can be shared with a photo.
  Tests do not change mappings, enable remote debugging or upload information;
  extra input observation stops when the test ends.
- Refreshed the bundled catalogue for offline first use.

## v1.0.3 — 2026-09-10

- Added alphabetical title sorting as the third Y sort choice.
- Grouped game-specific filters under Arcade game filters, excluding system
  cores from their counts and effects. Counts now reflect other filters and
  search, including zero-count choices.
- Controls includes separately recorded special controls; explicit zero-button
  counts are separate from Unknown. Provisional values are labelled in Details.
- Added a remembered Resolution filter for 15kHz, 31kHz and unknown entries.

## v1.0.2 — 2026-09-09

- Setup and Uninstall scripts use hyphenated filenames so MiSTer's Scripts menu
  can launch them. Downloader removes the previous filenames during an update.
- The installer INI includes an empty MisterZine-specific filter so global core
  filters do not exclude the app. Existing installer files need this line added
  manually or replaced with the current download if affected.

## v1.0.1 — 2026-09-09

- Held scrolling stops at either end of Options. Wrapping requires releasing
  the direction and pressing again while already at the end.

## v1.0.0 — 2026-09-09

- Main-menu installation with one-time Setup and two removal choices: keep
  favorites/preferences or remove all MisterZine data.
- Keyboard title find and remembered filters; separate Filters and Options.
- A single-row version selector, wrapped information, and L/R paging in Details.
- Action-first Options, a shorter default hold delay, and separate delay/speed choices.
- Options navigation wraps from the first item to Quit and back.
- A one-minute idle screensaver with dimming, full-height black scrolling lettering,
  a selectable delay/Off, and an immediate preview from Options.
- Clearer unknown-build-date wording and HDMI/CRT setup guidance.
- Refined rotation, artwork controls, safe-zone layout and header styling.
- Supervised Update All with live output, protected-write cancellation handling,
  recovery checkpoints, reconnection and saved result review.
- Reliability fixes for launching and shutdown, favorites/settings preservation,
  data refresh and card scanning, screenshot downloads, and menu launcher updates.
- Framebuffer compatibility with the September 2026 Linux driver.
- Opt-in remote debugging; detailed input/performance instrumentation stays off
  in ordinary installs. F12 screenshots remain available.
- Split user/developer documentation, bundled license notices and checked release assets.

## v0.2.1

- The pad's menu button returns to the MiSTer menu cleanly: the app notices
  Main took the screen back and exits, so the launcher can reopen it.
- Every visit starts at the top of the updated sort, like the site.
- Screen view: Up/Down walk rows, Left/Right change the shot.
- Faster held scrolling; status bar says "1206 releases".

## v0.2.0

- Main menu launcher: a "misterzine" entry in the main menu, enabled once
  from Settings. A resident helper opens the app when the entry's MGL loads,
  and puts the plain menu back when you quit. The database ships the MGL.
- The app's input reader ignores the launcher's own virtual keyboard.

## v0.1.1

- The downloader database no longer lists the drop-in ini: downloader rejects
  root-level ini files from a database. It stays a release asset for manual use.

## v0.1.0

First release. Runs from the Scripts menu on a 320x240 framebuffer, horizontal
or tate, with the gamepad.

- List of every misterzine row sorted by last updated (Y toggles debut), with
  card status per row, a "your last look" divider and a side or bottom pane
  with thumbnail and specs.
- Details with all specs, three shots, alternatives, and launch (A twice).
- Screen view: full-bleed screenshots, walk rows with left/right.
- Filters: type, source, rotation, players, genre, card status, favorites,
  changed since last look. Settings: safe zone calibration, rotation,
  prefetch, rescan, refresh, cache clearing.
- Live data from misterzine.fyi with an offline cache and an embedded
  first-run snapshot.
