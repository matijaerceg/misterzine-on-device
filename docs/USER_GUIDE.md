# User guide

## Installation

First, [set up your display](DISPLAY_SETUP.md) for your connection and restart
MiSTer if you change MiSTer.ini. Games displaying correctly does not always
mean MisterZine's screen output is configured.

The recommended installation uses the downloadable `downloader_misterzine.ini`
file. Keep it beside `downloader.ini` on the card, run Update All/Downloader,
then run **MisterZine-Setup** from Scripts once. Setup enables the **MisterZine
Arcade** main-menu entry and its automatic startup helper.

If another frontend is your main menu (Degauss, Console Mode), its Scripts list has
**MisterZine-Run**, which opens MisterZine directly; the frontend returns when
MisterZine quits. Opened that way, leave through Options -> Quit MisterZine or
the pad's Menu button (set to leave), as keyboard F12 stays with the frontend's
script session. Choosing MisterZine Arcade from the MiSTer menu itself works too.

Alternatively, add this section to `/media/fat/downloader.ini`:

```ini
[misterzine]
db_url = https://github.com/matijaerceg/misterzine-on-device/releases/latest/download/misterzine.json.zip
filter =
```

Use one configuration method to avoid duplicate database warnings. Keep the
database ID `misterzine` unchanged. Normal installations follow the latest
stable release; release candidates use an explicitly selected version.

The empty `filter =` applies only to MisterZine. It prevents global core filters
from excluding the app's files; your other databases keep their existing filters.

On stock MiSTer, **MisterZine-Setup** also offers **Fast menu start**. Turn it on to open MisterZine when you select it just after power-on, while other Linux services are still starting. Setup adds a MisterZine-only section to the default `MiSTer.ini`. Run Setup again to turn it off. Cards using an alternate INI or another menu frontend use the standard launcher.

Existing launcher settings and saved favorites/preferences survive an update.
Earlier versions' Scripts launch entry is replaced by the one-time Setup entry.
If the main-menu launcher was previously off, run Setup to enable it.
The main-menu entry was called MisterZine before; the launcher gives it its
new name, MisterZine Arcade, by itself after the update. An NFC tag, INI
line or script that opened the old entry needs the new file name, as
[troubleshooting](TROUBLESHOOTING.md#the-menu-entry-is-now-misterzine-arcade)
explains.

## Page navigation

Opening a page reveals it from the right with a quick, soft-edged wipe. Going
back reverses the direction. Changing the browsing view uses the same effect;
list movement, page jumps, and option adjustments remain immediate. Buttons
keep working during the transition. Options -> Display -> Page transitions
turns the effect on or off; the choice is remembered.

Games launch directly by default. In Options -> Display -> Launch transition, choose Hold Start to play the cabinet animation when you hold Start in the list, Details or artwork. A tap launches directly. Choose Always to play the animation on every launch, including when you hold Start for two seconds in the game slideshow. Press A on the option to preview the cabinet turning towards you with the game's screenshot on its screen.

## List and search

Each row has a favorite marker, title, on-card status, and date. Titles use a
narrow font so more of each name fits, and the status and date columns use
the same narrow font at the titles' height; Options -> Title font chooses the
font. A yellow β after a title marks a Patreon early-access core: Jotego's
betas need his jtbeta.zip, and Coin-Op Collection's alphas and betas need a
licence key for your MiSTer from their portal plus their filter overridden in
downloader.ini. Details says which, and the chip reads alpha or beta. A local
game, one read from an MRA on your card rather than from the catalogue, gets
the mark too when that MRA runs on one of these cores. The date column format
is chosen in Options -> Date format.

| Mark | Meaning |
|---|---|
| + | Current build on the card |
| ^ | Older build on the card, or an undated core that differs from the shipped build |
| ~ | On the card, build date unknown |
| - | Not found on the card |
| ! | The version Start would launch has a ROM problem (see Details); in the warning colour when MiSTer could not load it, greyed when the game may still run |

The scan compares each core file on the card with the build the catalogue
ships. Dated core filenames are compared by build date. Undated cores (Jotego's,
for example) are compared by file checksum against the shipped build, using the
same record Update All keeps, so “older build likely” means Update All would
replace the file. A core installed after the catalogue was generated is treated
as current. A core file is matched by name the way MiSTer itself loads it: the
exact name, or any file whose name starts with that name followed by an
underscore (Coin-Op ships `blkheart_mister_20260909.rbf` for `blkheart`).

Console, computer and other cores are found in sub-folders too. MiSTer's menu
opens any folder whose name starts with an underscore inside `_Console`,
`_Computer`, `_Other` and `_Utility`, such as `_Computer/_Other`, and so does
the scan. A core at the top of its folder still comes first: a copy in a
sub-folder, such as an old backup or a test build, counts only when the top
has none.

Arcade games can live in the usual `_Arcade` folder or in a separate collection. MisterZine checks top-level menu folders whose names begin with an underscore and that contain either `cores` or `_Arcade`. For example, Ongo Isolated keeps game launchers in `_Ongo/_Arcade` and their cores in `_Ongo/cores`. Use **Options -> Data -> Rescan card** after adding a collection. A matching game keeps its catalogue entry and favorites. When both copies are installed, Details lets you choose a version. Each copy uses its own collection's core. **Sources -> in INI** recognizes Ongo Isolated as Ongo.

Two sources sometimes ship the same MRA file name for different cores:
Coin-Op's and Kuze's Black Heart are both `_Arcade/Black Heart.mra`, and only
one of them can be on the card. MisterZine reads which core the file there
loads and marks the other game not found; its Details says whose version the
file is.

“On card, date unknown” means the scan found the files but cannot compare them
with the catalogue: the filename carries no date and the catalogue has no
checksum or core mapping for the row. It does not mean the build is old. File
modification times are not used as build dates, since copying or installing a
file can change them.

A date highlighted in green marks an entry added or rebuilt since your previous
visit, in every view, and the first line of the list counts them. Visits start
at the top of the view you left.

### Same game on several cores

When the catalogue has the same arcade game on two or three different cores
(for example a MiSTer core and a Coin-Op Collection core), the list shows it
once, as one closed entry with a plus and the game's name; the picture pane
says how many versions it holds ("2 versions"), and Options -> List ->
Version counts puts that number after the name too, "(2)". Press A on it to
open it: the plus turns into a
minus and each core's version appears right below it, and A on one of those
opens its Details as usual. A on the open entry closes it again. The grouped
entry has no Details, favorite or launch of its own; those stay on each
version. Its date is green when any version inside it is new or rebuilt since
your previous visit. If your filters or search leave
only one version, it shows as a normal entry. The Core, Favorites and Recents
views never group. Groups start closed each time the app starts or the
catalogue refreshes.

The grouped game's name dims when the card scan finds none of its listed versions. You can still highlight and expand the group.

Grouping is a beta feature for now: it shows when Show beta features is on
in Options -> Operation. With it off, every version is its own entry.

### Core batches

One core build often updates every game the core runs on the same day, and a
new core's games often arrive together. In the Build date and MiSTer debut
views, three or more games on one core with the same date fold into one closed
entry named after the core, such as "Capcom CPS-2 update (40)" (or "debut"
when the games are new). It opens and closes with A like a same-game group,
and its picture pane lists the games. A game grouped with its other versions
stays in that group instead. While you search, each match shows under its
core's entry, which starts open and reads "(1/40)" when only some of its games
match; A closes it for the rest of that search. Core batches are a beta
feature too, shown with Show beta features on.

### Games only on your card

Arcade games on the card that the catalogue does not list appear as well, with a "local" chip and "Local" as their source. The scan reads every `.mra` in these arcade folders except `cores` and arcade_organizer's `_Organized` copies. A file in an `_alternatives` folder joins the catalogue game it belongs to, and is listed as a local game only when it belongs to none. Title, year, maker, rotation, region, players and buttons come from the file itself; Details shows the file's path and the MRA category as a note. One row is shown per game however many copies are installed; the extra copies are offered as versions. A local game named like another game in the list shows the version its file gives after the name, or else its maker and year. Midway's cocktail Space Invaders Part II, a different game from Taito's in the catalogue, reads Space Invaders Part II (Midway, Cocktail). Local games carry no release dates, so they sit at the end of the date views (except a copy standing in for a greyed game, described below) and never count as new since your last look. To hide them, turn the Local source off in Filters -> Source/core; "in INI" in Options never hides them. Pictures for local games are fetched from images.misterzine.fyi by MAME set name, the only thing sent about the game; a game without a known screenshot shows a placeholder, and the app asks again after a week. Local games with a screenshot join the screensaver like any other. System BIOS files are not listed. A game whose core is not installed shows greyed, and Start says which core is missing instead of launching it (MiSTer would otherwise sit on a load that never finishes). When the catalogue later lists a game that was local, the row becomes the catalogue's and keeps its favorite, chosen version and launch history.

Some games are in the catalogue only for a core you have not got: a Patreon
core in early access, say, or one from a database you do not subscribe to.
That row is greyed, as it should be. If your card also holds a copy that runs
on a core you do have, whoever made it, that copy is listed too, as a local
game right under the greyed row, and its Details say that the catalogue has
this game only for cores that are not on this card. It keeps that place in
every order but Favorites and Recents, dates or no dates, and belongs to the
greyed row's letter, year or manufacturer group. Install the catalogue's own
core and the local row steps aside for it, taking its favorite, chosen
version and launch history along. If a game file on your card is not in the
list and you cannot see why, Options -> Troubleshooting -> Send a report lists
every file MisterZine leaves out, with the reason.
Options -> List -> Remember last view is on by default; turn it off to choose
a Default view for each new visit (Build date initially).
Press Y to open **Choose view**. It opens on the current view, which is marked with an arrow. Browse with Up/Down, press A to select, or press B or Y to cancel.
Browsing or cancelling keeps the current game, search and filters unchanged.
The **Edit available views...** row stays at the bottom of the popup; Up from
the first view reaches it directly. It opens the same checkbox editor as
**Options -> List -> Available views**, and B returns to the updated chooser.
Standard views come first: Build date, MiSTer debut, Original year, A-Z,
Manufacturer, Core, Favorites and Recents. Enabled genre views follow under
Genres. Long lists scroll, keeping the selected entry visible.
Recents lists the games launched from MisterZine, latest launch first, with
the launch date in the date column and L/R jumping between launch months.
Year orders games
by their original release year, newest first, with titles alphabetical within
a year and unknown or uncertain years last; a header line names each year,
the last one Year unknown, and the title takes the date column's room, with
only the card status glyph kept at the right.
A-Z and Neo Geo A-Z show the game's original release year beside its title. An unknown year leaves that space blank. Titles sort alphabetically, ignoring case and accents, with Game 2 before Game 10. A header marks each letter. Numbers and symbols appear under 0-9 before A.
Manufacturer groups the games by manufacturer: a header line names each one,
manufacturers run A-Z with titles A-Z under them, the date column shows the
original year, and L/R jump from manufacturer to manufacturer. Joint credits and licences count under the
first company named and corporate or regional suffixes are ignored, so Taito
Corporation Japan and Taito America Corporation sit under Taito and Data East
USA under Data East; Details still shows the full credit. Games without a
manufacturer come last under Unknown manufacturer.
Core groups the games by the core that runs them, a header line naming each
core the way Details does (Capcom CPS-1, Sega System 16B). The arcade cores
with more than one game come first, A-Z, so a maker's boards sit together;
every arcade core with a single game is gathered under Single-game cores after
them, and with non-arcade cores shown, Console cores, Computer cores and
Other cores follow. Titles run A-Z within a group, the date column shows the
original year, and L/R jump from core to core.
In the grouped orders (Year, A-Z, Manufacturer, Core) a group whose header has
scrolled off the top keeps its name pinned on the top line until its last
row has gone.
Favorites A-Z shows your starred entries in alphabetical order, with the original release year beside each title when known. L/R jumps between letters. Star a game with Y in Details or Select + A on the list.
Fifteen genre views, one per catalogue genre and off until Available views
turns them on, follow the standard views in the chooser: Shoot 'em ups, Fighting, Beat 'em ups, Run 'n guns, Platformers,
Arena shooters, Fixed shooters, Rail shooters, Light gun, Racing, Maze, Puzzle,
Sports, Tabletop & quiz and Other. Each lists the games of that one genre, as
the catalogue labels them, A-Z exactly like the A-Z view: the same letter
headers and L/R letter jumps, the same same-game grouping, and search and
filters narrow it further. The top bar names it Shoot 'em ups A-Z and so on,
with the count of games shown. A genre view that is on takes part in Remember last view and Default
view like any other.
Search and filters still apply. Remember last view also remembers Favorites.
Changing sort keeps the selected title, search and filters. All genre A-Z views show the original release year when known. The green since-visit marks appear in every order.
In alphabetical order, L/R jumps to the first title of the previous/next letter
in your current search and filters; the title lands centred with its header
line right above it, as in the Year and Manufacturer orders. Empty letters are
skipped; numbers and symbols share a group before A. In the date sorts, L/R
jumps between months: L goes to a newer month, R to an older one. Empty months
are skipped, each month's first result appears at the top, and its month/year
briefly appears in the status bar. Unknown dates share a final group. In the
Year order the same keys jump between release years. Press L on the first
group to wrap to the last one, or R on the last group to wrap to the first;
held, the jumps stop at either end. Up/Down wrap the same way in every view:
Up on the first title goes to the last, Down on the last back to the top, and
a held Up/Down stops at the end, as in Options.
Keyboard Home/End still jumps to the first/last title.
Hold L/R to keep jumping letters or months with the same Hold delay and Scroll
speed as Up/Down row scrolling. Releasing the button stops the jumps.
The app checks data on launch and every 30 minutes; Options can request a check
immediately. An unset system clock hides relative dates until trusted time is
available.
The end of the Options list shows **Catalog**, when the catalog was published,
and **Last checked**, the last successful check during this session. An older publication time can
still be current. Routine checks and data age stay out of the list's top bar;
connection failures and app-update availability remain visible.

Type a title in the list to search. Matching ignores case and spaces and works
together with Filters. Space opens the view chooser until a search has begun, then
it types, on a keyboard with a Button mapping profile too. Backspace edits, and held it erases quickly after the
Hold delay; Esc/B clears the query before B opens Options. Keyboard find currently uses a US layout. Search clears on restart;
filter choices are saved.

### Neo Geo games

Each recognised game has one list entry. A **+** after the title means you have more than one launch choice. For example, **Art of Fighting 2 +** can include the arcade and home cartridges. **Start** launches the standard cartridge when available. In **Details**, use **Left/Right** to choose another version. MisterZine remembers your choice for the next launch.

Search can take you directly to an installed version by name or set identifier. For example, searching **King of Gladiator** or **kog** finds the bootleg under **The King of Fighters '97** and selects it for Details or Start. Regional releases, prototypes and custom shortcuts keep their own launch targets. When two choices share a label, the picker includes the file path.

Neo Geo shortcuts and folder games have gameplay screenshots in the list and in **Details → Shots**. When a title screen is available, use Left/Right in Shots to switch between the two. Pictures download as you browse. Turn on **Options → Data → Prefetch shots** to download them ahead of time for offline browsing. Different shortcuts and regional versions of the same game share the downloaded pictures.

Open **Details** on a recognised game to see its arcade release year, maker, genre, players and controls. Shortcuts and games found by **Scan Neo Geo folder** share the same offline game information. Year and Maker views and the arcade filters use it too. The button count appears when the game's action buttons are documented.

Existing Neo Geo arcade game shortcuts (`.mgl` files) appear alongside other arcade games after the card scan. By default MisterZine reads shortcuts in the card root and MiSTer's underscore-prefixed menu folders, including nested folders such as `_@Favorites`. Use shortcuts that already work from MiSTer's menu. The original shortcut is launched unchanged, keeping its game path and configuration.

Turn on **Options -> List -> Scan Neo Geo folder** to find arcade cartridges. MisterZine follows MiSTer's folder priority. It checks USB drives 0 through 5 in order, then the network share, the card's `cifs` folder and finally the SD card. At each location it checks `NeoGeo` at the top level, then `games/NeoGeo`. The first folder it finds supplies the whole list of folder games, even if that folder is empty. For example, games in `/media/usb0/games/NeoGeo` take priority over the SD collection. On a case-sensitive filesystem, spell the folder `NEOGEO`, as the stock core does. After connecting or removing a drive while MisterZine is open, run **Options -> Data -> Rescan card**. Changing the scan setting also rescans.

The scan includes subfolders, loose `.neo` games, collections of them inside one ZIP, and Darksoft game folders or ZIPs containing the game's ROM pieces. A collection ZIP can also contain Darksoft folders. For ZIPs inside another ZIP, unpack the outer layer first. Only games in the arcade catalogue are listed. CD images, console-only titles and unknown games are skipped. Existing shortcuts take priority for the same target. Folder games use the standard Neo Geo core and an app-owned launch file, so the games folder can be read-only.

The **Core** view gathers these games under **Neo Geo**. For a separate A-Z list, enable **Neo Geo** in **Options -> List -> Available views -> Cores**, also reachable through **Y -> Edit available views**. This optional view starts off and follows your search and filters. To hide the games from every view, use **Filters -> Source/core -> Local -> Neo Geo**. Favorites, Recents, the exit chord and Return after game work as they do for other games.

You can keep filenames such as `3 Count Bout (3countb).neo`. When the full name has no catalogue match, MisterZine checks the final parentheses for a known set name. Your shortcut still opens the file at its original path.

Recognition covers the [Neo Geo arcade catalogue](NEOGEO_CATALOGUE.md), including known regional and revision names, for NeoGeo, NeoGeo_LLAPI and NeoGeoYC cartridge shortcuts. Other systems, Neo Geo CD and unrecognised game filenames are not imported. A missing core leaves the game greyed out. Recognition does not verify the game files or BIOS; the scan's `misterzine/mgl-report.json` explains why a shortcut was included or omitted. Preferences from the earlier separate Neo Geo test app stay in that test installation.

## Controls

The [Button mapping screen](BUTTON_MAPPING.md) (Options -> Controls) asks for six basic
assignments for controllers when first used and on manual entry, then combines input checking, action changes
and button naming in one table. Keyboard devices can retain typing or act as
arcade controls. It is free and needs no beta switch or code.

| Pad | Keyboard | List | Details | Artwork | Filters | Options |
|---|---|---|---|---|---|---|
| Up/Down | arrows | move | page information | | move | move |
| Left/Right | arrows | page, keeping the row centered | choose version | change shot | collapse/expand section or years | change value |
| L/R | PageUp/PageDown | previous/next letter in A-Z; newer/older month in date sorts; previous/next year, manufacturer or core | | | previous/next section | previous/next section |
| A | Enter | details | artwork | | toggle a value; open/close a heading | run action |
| B | Esc | Options / clear search | back | back | back | back |
| X | Tab | Filters | | | back to the list | |
| Y | Space | choose view | favorite | | only/all; all on at a heading | |
| Start | gamepad Start | launch remembered version | launch selected version | launch selected version | | |
| Select (held) | | + Y: Layout, + X: Art type, + Left/Right: rotation, + A: favorite | | | | |
| Menu | | Options; held 2 s: quit MisterZine (or quit at once: Options -> Menu button) | Options | Options | Options | back to the screen it was opened over |

A, B, X and Y are MiSTer's names from its define buttons screen. Button
mapping can rename them per pad, for example as Xbox letters, PlayStation
symbols or numbers.

A pad that has been defined in the MiSTer menu is read by MisterZine
directly, slot by slot: D-pad, A B X Y, L R, Start, and the stick you gave
the MiSTer menu, if any. A trigger or stick direction used as a button
counts once it passes a quarter of its travel, as in MiSTer. Each pad
follows its own definition, so two pads defined differently work side by
side. A button that is in no MiSTer slot does nothing here either; the pad
tester under Troubleshooting shows it with its raw code.

A pad with the standard Linux gamepad layout can browse immediately, even before you define it in MiSTer. The right button is A, the bottom one B, the top one X and the left one Y. The shoulders are L and R, the home or guide button opens Menu, and the hat and left stick move. B confirms and A goes back until you define the pad in MiSTer. The tester calls this “Linux default layout”. A physical pad that relies on MiSTer’s translated buttons can browse alongside pads that MisterZine holds exclusively. **Options → Controls → Button mapping** lets you customize a pad at any time.

Which button confirms follows the MENU OK you chose at the end of MiSTer's
define screen. If you put it on the button you defined as B, B confirms
here too and A goes back, and the legends say so; the table above then
reads with A and B swapped for that pad. Existing per-pad overrides remain effective. In builds with controller support,
use Options -> Button mapping to change assignments.

Hold Select on the list (the legend's last entry, Select +, is the
reminder) and the legend changes: Y cycles Layout, X switches Art type,
Left/Right turn the display through the Rotation choices (monitor CW,
horizontal, monitor CCW), and A stars or unstars
the game under the cursor (in the Favorites view an unstarred row drops
out and the cursor moves to its neighbour). Select alone does nothing, and
while it is down every other button waits, so nothing moves or launches by
accident. Layout, Art type and Rotation are saved, and all three are also in
Options. A turn made this way stops the display following the MiSTer INI
(Options -> Display -> Follow INI rotation goes off) and the notice says so;
turn Follow INI rotation back on to return to the INI's setting. A chord
names its new setting in the top bar for a moment; that notice, like any
other there, gives way at once to a press that changes what the bar shows,
such as Y changing the view or a letter typed for a search. The
Text layout shows no pictures, so X is left out of the legend and does
nothing there; Art type is still in Options, ready for the layouts that do.
Only a pad defined in MiSTer has a Select.

**Layouts:** List is the default: the full list with the small pane beside
it (or below it in tate). Split widens the pane to under half the screen
with a picture to match, leaving shorter rows. Picture runs the picture
across the screen. In horizontal it sits above a few full-width rows with
the details in a column beside it that stays put as you scroll, and a
vertical shot is centred in the picture's box. In tate it sits below the
rows; a vertical shot keeps its shape and the details sit beside it when
there is room, otherwise below in three lines. Text drops the pane: the rows alone fill the screen, so long titles
have more room in horizontal and tate shows more of them; A still opens the
details. Every layout keeps at least four rows, even with a wide safe zone.
Hold Select and press Y on the list to cycle the layout there, or pick one
in Options -> List -> Layout, where the help box draws all four.
The list and artwork move into place in a short animation, the same step on
every displayed frame, so a slow frame delays it rather than making it jump;
pressing again redirects it immediately. Display -> Page transitions also turns this motion
off. The screenshot stays visible while resizing when it is already loaded.

MisterZine holds a defined pad exclusively while it runs, so MiSTer sees
nothing from it: the button you defined as MiSTer's menu (OSD) button is
MisterZine's Menu button, opening Options by default (Options -> Menu button
can make it quit instead). A tap opens or closes Options as you let go.
Held for two seconds it quits MisterZine for the MiSTer menu whatever the
setting; a hint appears after 300 ms, and from then on the screen stays as
it was: letting go early neither opens nor closes Options. While the hint
is up, the line under the top bar fills green from left to right, reaching
the far edge at the moment MisterZine quits. The other two holds, B to
cancel Update All and B to leave the pad tester, fill the same line from
the moment B goes down.
A pad whose A or B MisterZine cannot read is left to MiSTer's translation,
as before. Keyboard F12 and the board's own button still hand the screen to
MiSTer, which closes the app.

The Details version selector uses one row. Its tally shows the selection and
total, such as 2/5. Left/Right chooses among installed alternatives; Start
launches the chosen version. A dim entry with a leading minus is not on the
card. A version name too long for the row scrolls back and forth, pausing at
each end, so alternatives that share a long prefix can be told apart.
The version chosen is remembered for that game, across restarts: Details
opens on it next time and Start launches it from the list and from artwork.
Alternatives are read from `_Arcade/_alternatives` and from the
`_alternatives` folder inside a database's own folder, such as
`_Arcade/_MeatCores` and `_Arcade/_rmCores`, including folders inside a
game's own, up to two deep (`_alternatives/_Akai Katana/_trainer`). A patched
set filed there under a new setname, such as a trainer, joins the game whose
name it keeps and whose archive it still loads; the picker shows it by its
folder and file name. A game that runs on your card
also offers its other sets found anywhere under `_Arcade`, including sets for
another core, when that core is on the card too: Pleiads, say, runs on the
Phoenix core, and its Centuri and bootleg sets on the Pleiads core. Such an
entry names its core in brackets, and leaves the list as soon as its core
leaves the card. A set is offered only under the game it belongs to by name,
so a family of MAME sets shared by two different games (Sprint 1 and Sprint
2) offers its uncertain sets under neither.
Choosing the main version again forgets the choice, and an alternative that
has since left the card falls back to the main version.
A green scrollbar thumb shows when more information is available. Long values
wrap, and Up/Down pages with an overlapping line, sliding the text smoothly;
the legend mentions Left/Right only when a game has more than one version
and Up/Down only when there is more to read.
Returning from artwork preserves the selected version and information position.

**Patches.** For games that have fan patches on
[Arcade Patches](https://arcadepatches.com) by strygo (English translations,
restorations, enhanced editions and arranged soundtracks for Capcom CPS-1 and
CPS-2 games), Details ends with a Patches group: one line per patch with its
kind, name, version and date, and whether a build of it is on your card. The
patches are kits you build on a PC from your own ROMs; once the built MRAs are
copied to the card (under `_Arcade/_Arcade Patches`), each one joins its game
as a version you pick with Left/Right instead of showing as a separate game.
A patch that is not on the card points to arcadepatches.com.

Artwork opens on the preferred flyer when available, otherwise the first
image. Left/Right chooses media and B returns; A and X have no action in artwork. Start launches the version
selected in Details. Any launch failure appears over the artwork.

**Options > List > Art type** offers gameplay, title and flyer. Flyers keep their
own shape. Games without the chosen extra artwork show a screenshot in the list.
Details includes every available screenshot and flyer; A opens the artwork view
for a larger look. Select + X cycles the list choice. Flyers download when needed
and stay cached for offline use. Availability depends on the catalogue;
[media preparation and sources](MEDIA.md) describes how extra artwork is added.

F12 on a keyboard saves a PNG to `/media/fat/misterzine/screenshots/`.
Screenshots work without remote debugging.

For arcade games, Details warns when the selected version's ROM files are not
all there. MisterZine looks inside the zip archives the way MiSTer does: it
follows MiSTer's storage search order, tries each archive the MRA names in
turn, and finds every file by its checksum, then by its name. Start checks
again, and for these it shows the warning instead of handing the game to
MiSTer:

- `Missing game ROM:` an archive the game needs is not on the card.
- `Incomplete ROM:` the archives are there, but a file the game needs is in
  none of them.
- `Unreadable ROM:` MiSTer cannot read the archive: it is damaged, compressed
  in a way MiSTer does not support, or an unpacked folder rather than a zip.

`Wrong ROM version:` means an archive has a file of the right name but
different content, usually from a different ROM set version. The warning
gives the file's CRC and the one the MRA expects, for example
`Wrong ROM version: bagman.zip (p3.bin) is 2a855523, the MRA expects 47504204`.
MiSTer loads the file
anyway and the game often runs, so Start still launches it. The exception is
an MRA that checks the whole ROM against a checksum: MisterZine rebuilds that
checksum from the files as MiSTer does. When it fits, only the MRA's note of
that one file is out of date, and nothing is shown; when it does not, MiSTer
refuses the ROM, and so does Start. A Jotego beta key (`jtbeta.zip`) that does not
match the MRAs shows this warning too.

Whether a missing `jtbeta.zip` stops the game depends on its core. A Jotego
beta core needs the key, so the warning says so and Start stops. An MRA copied
while its core was in beta can still ask for the key after the core goes
public, as Arcade Offset's The Simpsons (2 Players Free Play) does. For a core
the catalogue lists as public, this is only a warning: MiSTer shows a message
naming the missing file in a corner of the screen, and the game plays under
it. For a core the catalogue does not list,
MisterZine cannot tell, so it warns and Start goes ahead.

MiSTer takes each file from the first archive in the MRA's list that has it,
by CRC or else by name, and looks no further. When a later archive holds the
expected file, the warning ends with `MiSTer never reaches the one in` that
archive: Bagman (Stern Electronics, set 2) lists `bagman.zip` before
`bagmans4.zip`, so the parent's `p3.bin` is the one loaded. The MRA needs the
clone's archive first; that is a fix for the MRA's maintainers, since Update
All restores an MRA edited on the card.

`ROM check incomplete: couldn't read the MRA's ROM list` means MisterZine's
reader could not make sense of the MRA. MiSTer reads MRAs more forgivingly,
so Start still launches the game.

`MiSTer can't load ROMs while /media/fat/mame exists` appears on every arcade
game that needs a zip when the SD card has a folder named `mame` at its top.
MiSTer uses that folder in place of `games/mame` and then finds no zip at all,
not even the ones inside it. Move its contents into `games/mame` and delete the
empty folder.

After every card scan, a background pass runs the same check over every
arcade game on the card and every version it offers, so problems show
before you open anything: the list marks a game with `!` in place of its
card mark when the version Start would launch has one (yellow when MiSTer
cannot load it and Start refuses, dim lavender for a `Wrong ROM version:`
the game usually runs with), the version picker
in Details prefixes such a version with `!`, and Details counts the other
versions with problems ("ROM problems in 2 of 12 versions"). Filters ->
ROM check narrows the list to games with a problem in the version to
launch, in any version, or to games whose versions all checked clean;
while the pass is still running the section says how far it has got. The
first pass takes about 40 seconds for 3,000 files on a MiSTer Pi; its
verdicts are kept on the card (misterzine/cache/roms.json), so later
launches reread only the MRAs and zips that changed and the pass is over
in a second or two. It waits while the list scrolls or a page turns, and
runs below the drawing's priority, so it does not slow the list. Choosing
another version in Details moves the mark with it.

Options -> Data -> ROM report shows the pass's findings on screen: it clears the other filters and the search, sets Filters -> ROM check to a problem in any version and returns to the list, with the number of games in the status bar. A view that shows only part of the catalogue (Favorites, Recents, a genre or Neo Geo) gives way to the first enabled view that shows all of it. Clear all filters in Filters brings the whole list back. While the pass is still running, or when it found nothing the list can show, the row says so and changes nothing. The pass also writes `misterzine/rom_problems.txt` on the card: the zip files to add or replace, one to a line, then each MRA with a problem and what it is.

MisterZine cannot promise that a game runs: the card status describes
installation and core version, not a guarantee of playability.

## Options

Options is in five groups, each under a grey heading with a small mark and
a rule and an expansion arrow: Data (a diskette: Refresh data now, Run Update All, Last update
result, Rescan card, Prefetch shots, Clear image cache), List (stacked
lines: Sources, Filter by rotation, Available views (with Remember last view and its
conditional Default view beneath it), Title font,
Art type, Date format, Layout), Display (a monitor: rotation,
screensaver delay, style, brightness and info, safe zone, HDMI picture), Controls
(an arcade stick: Button mapping, Menu button, Scroll speed, Hold
delay) and Operation (sliders: the main menu shortcut, Open at boot, Return
after game, Exit game with). Troubleshooting, Credits and Quit sit below the sections and
are never hidden by collapsing one. Only Data starts expanded. Select a
heading and press A to open or close it, or Right to open and Left to close.
Several sections can stay open. MisterZine remembers their state during the
session, including trips through Filters and subpages; restarting restores
the default. Left/Right on a setting still changes its value.
A row that only applies given the row above it (Rotation under Follow INI
rotation, the screensaver's style, brightness and info, Open at boot, Return
after game and Exit game with under the shortcut) sits a step in behind a small branch mark.
Values line up in one column; a small arrow at the right
edge of the top or bottom row shows when more options sit above or below the
visible part of the list. The legend in the bottom bar follows the selected
row: Change with the arrow that can still move on a choice row, A with what
it does where A acts (Preview on the screensaver rows, Open, Edit, Run,
Refresh, Rescan, Clear, Quit), and only Back on a greyed row.
The framed text under the list describes the selected
option. The build version, the catalogue date and the last check are grey
rows after Quit MisterZine, at the end of the list. B
(or the Menu button) returns to the screen Options was opened over: the
list, or Details, the artwork or Filters when the Menu button opened it
there, Filters as you left it. The next B reopens Options on the row you
left, the way the list keeps its row; Filters opened from the list always
starts at its top. Held
scrolling stops at either end. Release and press Up again from the first item
to wrap to Quit, or Down from Quit to wrap to the first item. L and R jump to
the heading of the previous or next section (Data, List, Display, Controls,
Operation), stopping at either end; keyboard Home/End still go to the first
and last row. Rows marked ↗ open another screen or editor.

- **Prefetch shots:** downloads the full picture set in the background.
  Off downloads pictures as you browse. The tally counts pictures, not games:
  a game can have a gameplay, title and third shot, and a picture two games
  share counts once. A picture the image service does not have never arrives,
  so a finished tally can stay a few short.
- **Clear image cache:** removes downloaded pictures, which return as needed.
- **Show deprecated cores:** off by default. Turn it on to include cores marked
  deprecated in the catalogue. This choice is remembered and is unaffected by
  Clear all filters. Hidden cores keep their saved favourites.
- **Mature games:** hide by default. Games with adult or suggestive content,
  as MAME's category list marks them plus a few the catalogue adds, are
  covered. Show lists them like any other game. Pixelate turns their screenshots into coarse blocks everywhere and
  keeps them out of the screensaver. Hide removes them from every view,
  search, the counts and the screensaver, and Clear all filters leaves this
  choice alone. A local copy of a mature game is covered too.
- **Show non-arcade cores:** off by default, including after upgrading an older
  installation. Turn on to include console, computer and other cores. This
  preference applies to every browsing view, search, Favorites, catalogue counts
  and refresh announcements. Hidden favorites and Type selections are kept;
  clearing filters does not change this preference. Upgraded installations show
  a one-time explanation. Hold A for two seconds to continue; the progress line
  fills while held. Releasing early resets it.
- **Sources:** all by default. **in INI** shows games from the databases listed in the card's `downloader.ini`, the file Update All rewrites on every run, or in the drop-in files Downloader reads beside it (`downloader_*.ini` and the `downloader` folder, such as blahm1d's `downloader_blahm1d.ini`), so a source you never enabled (Coin-Op, Meathax, rmCores, Jotego, Slop Cores, kuzecores, blahm1d, bazset or rossops) stays out of the list, search, Favorites and the Filters panel, and the release count leaves it out too. The file is read at every card scan: launch, Rescan card and the rescan after Update All. Without database sections Downloader fetches MiSTer Distribution alone, and the option follows that; without any `downloader.ini` nothing is hidden and the help text says so. Sources the app does not know stay visible. rmCores rows are rmonic79's own builds of games the MiSTer Distribution also has, with CRT Adjust and V-Size on the analog output and a pause overlay; Details says so under Source. This checks which sources are configured, not which games are installed. To hide missing games, use Filters > On the card > found on card.
- **Source files:** opens a read-only list beneath Sources, available for both **all** and **in INI**. It shows each Downloader INI location as used, missing, unreadable or skipped, followed by the database sections and matching catalogue sources from each used file. Paths start at the card root; long paths wrap. The first readable main INI wins: `downloader.ini`, then `Scripts/downloader.ini`. Only its neighbouring `downloader/*.ini` and `downloader_*.ini` files contribute sources. The page also identifies Downloader's implicit MiSTer Distribution default when the main INI has no database sections. Rescan card refreshes the page. The same information is included in troubleshooting reports; database URLs are omitted.
- **Filter by current rotation:** off by default. On immediately shows only
  entries explicitly marked Horizontal when the interface is horizontal, or
  Vertical when it is rotated either way, whatever set that rotation (the INI or
  a manual choice). Unknown orientations and system entries without matching
  orientation metadata are hidden, including in Favorites. Search and other
  filters remain active; saved manual rotation filters are temporarily
  superseded and restored when this option is turned off. Filters shows the
  active rule, and it follows the interface when the rotation changes.
- **Remember last view:** a child of Available views, on by default, including after
  upgrading. Reopens in the view you left. Turning it off reveals **Default
  view** one level further in: choose the enabled view used at startup.
  Core updated is the initial default; a disabled default falls back to the
  first enabled view. Changing either preference leaves the current view alone.
  The default applies on opening MisterZine, including at boot and when it
  reopens after a game or a restart. Returning from Options, Details or Filters,
  waking the screensaver, and rescanning keep the current view. Return after
  game also tries to select the game just played within the starting view.
- **Available views:** the shared checkbox editor for the Y chooser, also
  reached through its **Edit available views...** row. Standard views and
  Genres have separate headings on the same page. A toggles a view; B returns
  to the entry point. Standard views start on except Recents; all fifteen
  genre views start off. Existing saved choices carry over.
  The last enabled view cannot be disabled. Disabling the current view moves
  the list to the next enabled view. The Options row counts both families,
  such as "Available views (7 of 23)".
  Recents keeps up to 100 games launched from MisterZine, latest first, each
  once. Its history remains saved even while the view is disabled. Genre
  views list one genre A-Z, with the same search and filters as other views.
- **Title font:** narrow tall by default, a condensed proportional font that
  fits about a third more of each title on a row, made one pixel taller so
  its capitals and lowercase match the body font's height. Narrow is the
  original, shorter face. Normal uses the body font for titles. The status
  and date columns always use the narrow font at the titles' height.
- **Art type:** gameplay (default), title screen, silent video or flyer.
  The list falls back to screenshots when the chosen media is unavailable.
  Details and artwork include every available type. Hold Select and press X to cycle,
  in any layout but Text, which shows no pictures.
- **Layout:** List (default), Split, Picture or Text, as described under
  Layouts above. The help box draws the four at the current orientation
  with the chosen one framed. Hold Select and press Y on the list to cycle
  them there.
- **Date format:** how list dates read: MM-DD (default), DD-MM, Mon D (Sep 7),
  D Mon (7 Sep) or YYMMDD (260907). The help line shows today's date in the
  chosen format. Rows from earlier years show the year alone, except with
  YYMMDD, which always carries the full date.
- **Version counts:** shown while same-game grouping is on (a beta). Off
  (default): a grouped game's entry shows its plus and name only. On: the
  name is followed by how many versions the entry holds, "(2)". The picture
  pane says "2 versions" either way.
- **Follow INI rotation:** on by default, including after upgrading. Every
  startup reads `osd_rotate` from the MiSTer INI that is currently active: the
  main MiSTer.ini, or the alternative INI (`MiSTer_*.ini`) you selected in the
  MiSTer OSD, the same one Main itself uses. `[Menu]` and `[MisterZine]`
  sections override the global setting in file order, as Main applies them to
  MisterZine's menu entry. Turn this off to choose a rotation yourself below and keep it
  across launches; turning it back on applies at the next startup. MisterZine
  never edits the INI. If the file cannot be read, the saved manual rotation is
  used.
- **Rotation:** available when Follow INI rotation is off. Left/Right turns the
  image in that direction and the choice is saved. The labels describe the
  monitor's clockwise/counterclockwise turn. While following the INI, the row
  shows the current rotation in grey and cannot be changed here. On the
  list, holding Select and pressing Left/Right makes the same turn (and
  turns Follow INI rotation off).
Screensaver settings are under **Options → Screensaver**. Preview starts it immediately, even with delay off; waking returns here.

- **Screensaver delay:** after 1 minute idle by default, blur and dim the picture
  into a soft glow over a second and scroll full-height black MISTERZINE
  lettering, with glinting chrome edges, across it; a key brings the picture
  back sharp in a quarter of a second. Left/Right chooses Off, 1, 2,
  5 or 10 minutes. A previews it immediately, even when Off. The first browsing
  button or typing key wakes without acting; release it before pressing again.
  The pad's Menu button opens Options (or quits, per Options -> Menu
  button; held 2 s it quits either way). The sweep covers the whole picture,
  including safe-zone margins, in horizontal and tate layouts. Background data
  downloads and Update All continue while dimmed.
- **Screensaver enabled:** switch automatic activation on or off separately from Delay (1, 2, 5 or 10 minutes). Disabling keeps your chosen delay and style; preview still works.
- **Dim screensaver:** choose Dim as the third style to darken the current screen without animation. Brightness uses three touching boxes: one filled means 33% (default), two filled means 66% of the original brightness. Press A to preview.
- **Snowfall screensaver:** the current screen breaks into drifting pixels over five minutes, leaving black. Releases scatter through a moving brightness range, from bright to dark. Coloured pixels sampled from the original image keep falling from above indefinitely. Press A to preview; other buttons wake without acting.
- **Screensaver style:** what the screensaver shows. Lettering (default) is the
  MISTERZINE sweep above. Screenshots shows one arcade game's gameplay
  shot after another, every arcade game in the catalogue in a shuffled
  cycle, each new one wiping in from the side behind a soft, wandering
  edge about every twelve seconds. Once a shot is in, what the main view's
  pane says about the game (title on one line, cut short with an ellipsis
  when long, card answer, kind, core, year and maker, rotation, players,
  controls, badges) is typed out in a bottom
  corner, the other one each time, a character a frame on black strips
  that grow with the letters, behind an underline cursor that blinks
  once the block is complete. Online, a shot the card lacks is
  downloaded when its turn comes; offline, only the shots on the card show
  (Prefetch shots fills the card). Hold Start for 2 seconds on a shot to
  play that game: the picture comes up to full brightness and a line
  fills under the title; let go early and it fades back and stays a while
  longer. A hold that catches a wipe half way turns the wipe back, since
  the game you meant is the one you were looking at, and the shot on its
  way comes next once you let go. For a game that is not on the card the
  hold only says so. Every other button wakes. With no shots to show at
  all, the lettering runs instead.
- **Screensaver brightness:** with the screenshots only. Two touching boxes show the level: one filled for half, both filled for full. Half (default) shows the
  shots at half brightness, kinder to a CRT, and holding Start brings one
  up to full; full shows them at full brightness throughout.
- **Screensaver info:** with the screenshots only. Full (default) types out
  what the pane says about the shot's game; title only types just the
  title; none leaves the picture alone. Holding Start still shows the
  title over its filling line whichever is set.
- **Only on card:** screenshots of games found on the card, including older versions.
- **Match rotation:** games matching the current horizontal or tate orientation; unknown orientations are excluded.
- **Favorites only:** screenshots of starred games.
- **Resolution:** All, an original game resolution category (such as 15 kHz), or Unknown. Independent of list filters.

Brightness, Info and these four filters appear only with Screenshots selected.
Their values are remembered when switching styles. Filters combine; if no
screenshots match, lettering runs instead and the Preview help explains why.

- **Safe zone:** opens the safe-zone editor. D-pad moves the top-right corner of the safe frame;
  Right/Up grows it and Left/Down shrinks it. B saves. Margins can reach 40 px.
- **HDMI picture:** Full display, 320x240, or Fit 4:3. **Full display** is
  the default for new installations; existing installations keep their saved
  choice. It uses both HDMI dimensions with square integer-scaled pixels, at
  much the same text size on every display: 480x270 on 1080p, 426x240 on 720p
  and 1440p, 455x256 on 1366x768, or 270x480 as viewed in tate on 1080p. Where
  a display's size does not divide evenly, the picture stops a pixel or two
  short of the edge. **320x240** keeps the classic
  canvas size. **Fit 4:3** keeps a 4:3 picture, sized to the HDMI height:
  360x270 on 1080p, 340x256 on 1024x768, or 400x300 on 1600x900.
  Changes apply live after a brief pause, keeping your place in Options.
  At 1440p and 4K, which MiSTer sends with every pixel doubled across,
  MisterZine compensates, so each choice keeps its proportions.
  On widescreen displays Full display gives tate more rows and horizontal
  layouts more width; on 4:3 displays it matches Fit 4:3. Screensavers use the
  expanded canvas too. On widescreen horizontal displays,
  Picture puts a narrow title list on the left, full-height artwork in the
  middle and information on the far right. The narrow list keeps favorite
  stars and omits status/date columns. On 4:3 it retains the stacked arrangement.
  Tall tate Split and Picture layouts reserve the full caption area below
  horizontal art. Low-resolution CRT modes retain their existing sizing:
  320x240 on a 240-line direct-video mode, 320x288 on the 288-line mode a
  50 Hz menu (`menu_pal=1`) gives, each doubled across to fill the line.
  Unusual video timings that cannot fit a bounded canvas fall back to Fit 4:3.
  If a live switch fails, MisterZine attempts to restore the previous picture.
- **Launch transition** defaults to Off. Hold Start plays the cabinet animation when you hold Start in the list, Details or artwork. Always also plays it on a tap and when launching from the game slideshow. Press A to preview the animation.
- **Button mapping:** six basic controls, then a controller-check table.
  Press an input to identify it; hold for one second to change its action or OSD name.
  New keyboards can instead be accepted for ordinary typing without remapping.
  It replaces the old OK button and Button labels options. A label set or OK
  button saved with those still applies to a pad until you map it here.
  Choosing the paired action (OK/Back, Left/Right, Up/Down) previews an explicit
  swap between two tested buttons before saving both changes together.
- **Keyboard use:** shown when a keyboard is connected. Choose Keyboard
  to let unassigned keys type, or Controller / pad to keep them from typing.
  Existing assignments stay intact; an unconfigured controller needs six basics.
- **Menu button:** what the pad button you defined as MiSTer's menu (OSD)
  button does in MisterZine, which holds a defined pad while it runs: Options
  (default) from any screen, closing it when it is up, or quit MisterZine
  for the MiSTer menu, as earlier versions did. With Options chosen, holding
  the button for two seconds quits as well, so the way out is always there.
  Keyboard F12 and the board's button still quit.
- **Scroll speed:** 10, 20, 30 or 60 rows/pages per second once a hold repeats.
- **Smooth scrolling:** shown beneath Scroll speed at 10, 20 or 30 Hz. On (default)
  adds intermediate list movement; off moves whole rows. Both choices animate
  in the preview. Releasing finishes the current step. The choice is saved
  even when 60 Hz hides it.
- **Hold delay:** short 200 ms, normal 300 ms (default), or long 500 ms before
  navigation repeats. Artwork and calibration retain their own timing.
- **Main menu shortcut:** the MisterZine Arcade entry in the MiSTer main
  menu. Off removes the menu entry and boot hook. If the
  launcher opened this session, it returns to Menu before stopping. Turning
  the option back on puts both back. With it off, open MisterZine through
  Scripts -> MisterZine-Run (or run Setup again).
- **Open at boot:** off by default. On: once the MiSTer menu is up after a
  power-on or reboot, the launcher picks the MisterZine Arcade entry for you, the same
  way you would. A `bootcore` in the INI takes precedence and nothing happens.
  Needs the Main menu shortcut.
- **Return after game:** off by default. On: when a game you started from
  MisterZine exits to the MiSTer menu, the launcher picks the MisterZine
  Arcade entry again and the list opens on that game: in the
  view it starts in when that view lists the game, otherwise in the view you
  launched it from (with Remember last view off, MisterZine starts in the
  Default view, which may not hold it). A game the current filters hide is
  not shown; the list opens at the top. To leave a game for the menu without
  the Exit game with buttons, open MiSTer's OSD, press right for the System page and
  choose Reboot with a short press (holding it restarts the whole MiSTer).
  Reset on the game's own OSD page only restarts the game, and Exit only
  closes the OSD. Games
  loaded some other way, and quitting through the Menu button, do not bring
  it back. Needs the Main menu shortcut, also when you opened MisterZine
  through Scripts -> MisterZine-Run (as Degauss and Console Mode do).
- **Exit game with:** off by default (called Exit chord before v1.2.22). Select+Start, or L+R+Select+Start, held
  together for one second inside a game you started from MisterZine leaves the
  game for the MiSTer menu, or for your frontend's menu under Degauss or
  Console Mode; with Return after game
  on, MisterZine reopens on that game. The buttons are the ones you defined in
  MiSTer's define-buttons screen, so the chord is the same on every defined pad
  (a pad MiSTer has not defined uses the standard Linux gamepad layout). It is
  read from the pad while the core runs, so it never reaches the game. A quick
  pass over the buttons does nothing; a wireless pad's own power-off hold is
  longer. SNAC controllers and pads whose Select or Start sit on an axis are
  not seen. Start on two pads and Select on two pads are the cabinet's way:
  Start, or Select (the coin button in most arcade cores), held for one
  second on two controllers at the same time, which no game asks for. They
  need two controllers that MiSTer sees as separate pads, so a two-player
  stick that shows up as one pad cannot use them. Needs the Main menu
  shortcut, also when you opened MisterZine through Scripts -> MisterZine-Run.
- **Troubleshooting:** a guided Start-button test, a pad tester, and an
  A/Enter game-launch test, with results you can photograph. The last result
  survives restarting. The pad tester lists every connected pad with the raw
  button code in each MiSTer slot and which button is its OK button, then
  shows each press as it happens: which pad, which button, which slot and
  what MisterZine does with it, plus the gap since the previous press. Hold
  the back button for two seconds to leave it.
  See [troubleshooting](TROUBLESHOOTING.md#start-does-not-launch-games).
  **Send a report** describes your card to the developer (settings, filters,
  local games, every game file left out of the list and why, the card's
  folders and core files, how the main-menu entry is set up, recent log
  lines) and shows a code to post where you
  asked for help; a copy stays on the card as `misterzine/report.txt`. See
  [Send a report](TROUBLESHOOTING.md#send-a-report).
- **Credits:** a page naming the developer, the people whose work MisterZine
  builds on (MiSTer, Downloader and Update All, the fonts), the Patreon
  supporters (current, and past once anyone has moved on: support ends, the
  thanks do not) and, under Special thanks, the early adopters who tested it
  and sent feedback. Both lists come from misterzine.fyi with the
  catalogue check, so they stay current without an app update; a device
  that has never been online shows the lists as of its build. Up/Down move
  through the names; B returns to Options.
- **Quit MisterZine:** the last row: back to the MiSTer menu (or to the
  frontend that opened MisterZine). The pad's Menu button held for two
  seconds does the same.

Filters start with Clear all filters, greyed out until a filter is active, then On the card, ROM check, Since last look, Type and Source/core. Pressing Clear all filters moves the selection to the first heading. The same edge arrows as in Options show when the list continues above or below. Favorites is a main-view mode and still respects all these filters. Press Y on a value to select only that value in its section, leaving all other sections and your search unchanged. Press Y again on that value to enable all values in its section. A still toggles values individually. On a section heading, A opens a closed section or closes an open one, the same as Left/Right; the legend reads "A ▶ Open" or "A ◀ Close" to match the selected heading. Y on a heading turns every choice in its section back on, leaving the other sections and your search unchanged; the legend offers "Y All on" only while that section has something turned off, and Y on a heading never turns anything off. For Since last look, Y toggles the choice.

Filters -> Original release year groups arcade games into decades. A toggles
the selected decade; Right expands its individual years and Left collapses
them again, returning to the decade's row. Left on a collapsed decade closes
the section. Each time you open Filters, only sections
with active choices start expanded. Unchanged sections start collapsed.
A right/down arrow marks collapsed/expanded sections. An asterisk after the
arrow marks active filters, including the current-rotation rule. It disappears
when that section returns to its defaults. Collapsing
changes only the display, not your filter choices. L/R jumps to the
previous/next section heading. Keyboard Home/End still goes to the first/last row.

In the main list, Filters and Options, Up/Down keeps the selected row near the center,
and Left/Right moves a screen of rows at a time with the same centering.
Scrolling stops at the beginning and end so the list stays filled. Main-list
letter/month jumps still align the first row at the top; moving Up/Down resumes
centered scrolling.
Y shows only that decade or year; press Y again to enable all years. A mixed
decade shows `[-]`. Choices are saved and combine with your other filters.
Unknown or uncertain years have an Unknown choice. System cores are unaffected.
These are the games' original release years, not their MiSTer debut/update dates.

The first line of every view is the since-visit status: **2 added, 1 updated
since your last visit, yesterday**, or **nothing added or updated since your last
visit** when the catalogue has not changed. It counts the whole enabled
catalogue, not the current search or filters, and on your first visit it explains
the marks to come. Each changed entry carries its own green date wherever it
sorts, so an entry the catalogue added late under an old date is still found,
and the Since last look filter lists exactly those entries.
The On the card and ROM check choices count within your search and the other
filters, like every other section: with Beta off, a game on a beta core that
lacks its key no longer counts as a ROM problem, whichever database its MRA
came from. Favorites mode
always shows favorites only;
use Y in the main view to leave it.

The **On the card** filters use the last complete scan as soon as the list opens, including when you return from a game. If a new catalogue downloads, you can browse and launch from the previous list until the card check finishes. The list then updates and keeps your place if the game is still visible. An empty card filter shows **Checking card...** during the first scan. After an interrupted update, previously found games can appear while the scan verifies their files and versions.

Options -> Rescan card shows a result screen
with up-to-date, older, undated, missing and unknown totals for the enabled
catalogue. Under its heading it says how many releases became up to date
since the statuses on show, such as "Newly up to date: 12 (9 updated, 3
installed)": updated means the card had an older copy or one of unknown
date, installed that it had none. "No longer up to date" follows when a
release went missing or fell behind. A rescan made before any status was
known, while the scan at launch is still running, says neither. B closes it even
while scanning; completion does not interrupt the screen you moved to.
Unreadable card scans retain the previous inventory and show a failure banner. Failed or incomplete scans retry automatically, even offline, starting after 30 seconds and spacing out to once every 10 minutes. Repeated identical failures do not keep showing the banner. **Options -> Data -> Rescan card** retries immediately. A downloaded catalogue stays pending until the card can be checked successfully.

MisterZine checks GitHub for a newer stable app release on launch and every 30 minutes after a successful check. If Wi-Fi is still connecting, it retries shortly and spaces out further attempts. When an update is available, the main bar shows **App update** and the Update All row reads **Update MisterZine + all**. On cards with Downloader, **Options → Data → Update MisterZine only** is available even before the first check succeeds. Connect to the internet to run it. Development and prerelease builds skip stable downgrade notices.

By default, **Type** offers Stable and Beta directly and the **Game filters**
section contains Rotation, Resolution, Genre, Patches, Controls, Buttons and
Players. Enable **Options > List > Show non-arcade cores** to restore the broader Type
choices and the **Arcade game filters** heading.

With non-arcade cores enabled, the **Arcade game filters** section contains Rotation, Resolution, Genre,
Patches, Controls, Buttons and Players. These choices affect arcade games only; Type
controls whether console, computer and other cores appear. Excluding Arcade
hides its filter section while retaining your choices for later. Under Type,
Arcade opens (Right, or X) into Stable and Beta, the Patreon early-access
cores (alphas included), like
a decade opens into years: A toggles one, Y shows only one, and a mixed choice
shows `[-]` on Arcade. Turning both off is the same as turning Arcade off.

Under Source/core, a source opens (Right, or X) into its arcade cores, named as
in the Core view, the same way: first **Single-game cores**, one choice for all
its cores that run one game in that source, then each core that runs more. A toggles one row, Y shows only that row, and a source
with some rows off shows `[-]`. A source with only one row to show (a single
core, or only single-game cores) does not open. Single-game cores turned off
stay off as the catalogue adds more; a core that gains a second game moves to
its own row and keeps its choice. A core two sources ship is a separate choice
under each. Turning every row of a source off is the same as turning the
source off.

Counts reflect your search and the other filter sections. A choice's count ignores its own section, so unchecked choices still show how many entries they could include. Choices remain selectable at zero. Y on a value twice, or Y once on the section's heading, enables every choice in its section; Clear all filters restores the ordinary filter choices within your enabled catalogue; it does not change Options preferences.

Resolution uses the catalogue's 15kHz/31kHz labels. **Unknown** means that value
is missing. Controls includes separately recorded special controls such as
spinners, paddles and trackballs. A button count alone does not identify a
buttons-only game. **0 buttons** requires an explicit zero in the catalogue;
older feeds that omitted zero counts still show those entries as Unknown.

**Patches** lists the kinds of fan patch Arcade Patches publishes:
Translation, Restoration, Enhanced and Arranged soundtrack, plus None for games
without one. A game with patches of two kinds stays listed while either kind is
checked; turn None off to see only patched games. The section appears once the
catalogue lists any patch.

Provisional values are supplied from fallback sources pending the curated
Arcade Database. They match their ordinary filter categories and are marked
"(provisional)" in the game's details.

## Update All

Catalogue visibility does not change what Update All updates. It continues to
use your normal updater configuration.

Details tells you, under Source, whether Update All brings a game's source to
your card. "This card fetches MiSTer Distribution" means it already does.
"Coin-Op Collection is switched off on this card" means Update All includes
that database but its toggle is off in Update All's settings; turn it on and
run it. "Does not include Meathax (MeatCores); add a [meathax/meatcores]
section to downloader.ini" names the section to write for a source Update All
does not carry, the same lines the tracker site's Sources menu hands out. The
line reads the card's `downloader.ini` at every card scan; before one, or
without the file, it says only whether Update All includes the source. Patreon
early-access games keep their own line about the key they need instead, and
games only on your card have none.

Choose **Run Update All** in Options. Browsing pauses while a dedicated screen
shows stages, elapsed time, an activity spinner and a live log. Stages are
milestones, not a percentage of bytes downloaded.

**Update MisterZine only** sits above Update All on cards with Downloader. It runs Downloader for the MisterZine database alone (`--run-only misterzine`). You can start it manually even when the current version is already installed. After an upgrade, A restarts MisterZine into the new version.

It uses whichever Downloader the card has: `Scripts/downloader.sh` when
Downloader is installed as a script in its own right, and otherwise the copy
Update All keeps in `Scripts/.config/downloader`, which is where that script
runs Downloader from anyway. A card with neither is not offered the row at
all; use Update All.

Up/Down scrolls output; L/R pages. Hold either to repeat using your Hold delay and
Scroll speed settings, during a run or in a saved result. Scrolling back freezes the displayed log
snapshot, and reaching the bottom resumes live output.

**Hold B for two seconds to request cancellation.** If a system write is
detected, cancellation waits for it to finish. Cancelling does not undo
completed updates. Restart messages reflect Update All's saved reboot policy.

The supervised updater continues if the app closes. Reopen MisterZine to see
its progress. On completion the card is rescanned, and the result says what
that rescan changed in the same words ("Checking card..." until it has
finished); a MisterZine-only update leaves the games alone and says
nothing. Results appear once and B
acknowledges them; **Last update result** reopens the saved output (of either
kind of run) without starting another update. After an interrupted run or restart, the app reports
the last known state rather than assuming success.

For an Update All run started from Scripts or Remote, quit MisterZine first,
let the updater finish, then reopen. The menu launcher waits while it detects
an external updater. Use the Options action when you want the supervised screen.

## Removal

Quit MisterZine and wait for any updater to finish. In Scripts, choose
**MisterZine-Uninstall**. Up/Down selects a choice, A/Enter selects and confirms,
and B/Esc cancels.

- **Keep favorites and preferences:** removes app files, pictures, logs and
  launcher setup. Keeps `favorites.json`, `settings.json`, `state.json` and
  their recovery/backup files under `/media/fat/misterzine/`. State includes
  remembered filters and last-look information.
- **Remove everything:** removes that saved data as well.

Both choices unregister the `misterzine` database through the installed
Downloader, including its configuration entries. Other databases and startup
services are preserved. Removal uses the installed Downloader locally and
requires its `--uninstall` feature. If it is too old, update Downloader first.

If Downloader reports a removal failure, the helper stops before cleaning up
local data. Follow its reported recovery instructions and retry. Setup can
restore the main-menu entry if removal stopped after disabling it.

To reinstall, repeat the README installation steps. Preserved favorites,
preferences and filters load automatically.

## MisterZine codes and optional features

Everyone installs the same app and receives the same updates. The ordinary app
works without a code. Options -> Operation -> Your access lists your saved access
month and the covered features. Select Enter MisterZine code there to enter the
six-digit code from the MisterZine Patreon post. With no saved code, the page
says **No code entered**.

A month such as **Oct 2026** means the code covers Supporter extras introduced through
that month; [MisterZine codes](CODES.md) lists what each month unlocks. It is not an expiry date or a subscription deadline.
**You do not need to stay subscribed.** Newer codes include earlier features;
entering an older code never reduces your access. The same code applies across
supported MisterZine apps; enter it in each app. Keep a copy. In months without
new gated features, the latest existing code stays current.

Each Supporter extra has an earliest eligible code month. A star marks a Supporter extra:
**Your code unlocks it forever**, including after beta. The Greek beta sign marks
an experimental feature. Free beta features need only the Beta toggle, never a code. A feature may be both Supporter and beta; leaving beta
does not remove its Supporter requirement. Updates and fixes to an unlocked
feature do not move its required month forward.

Show beta features is a separate preference in Operation, off by default.
Switching it on enables free beta features. Supporter betas also need a qualifying code. Switching it off hides and stops them while keeping their preferences.
Your access groups Supporter extras separately from Free beta features.
Covered Supporter betas show **Beta off** when disabled; their help confirms
your code covers them and asks you to enable Beta. Free betas are listed only
with Beta on, with a reminder in their place when it is off.
Stable Supporter options remain visible without a code. Locked rows and their
code screens show the required month and your current access.

Codes still work after later app updates or on a fresh installation. Keeping
preferences during uninstall also keeps saved unlocks.


Your access pairs feature names with their status in two columns, falling back
to stacked rows where the full text would not fit. **Forget code** at the bottom
opens a confirmation: hold A for two seconds to remove all saved unlocks on this
device, or B to keep them. Your settings stay saved, and your code still works;
enter it again to restore access. Beta stays as you set it. Leave it on to
try free betas and inspect locked Supporter betas, or turn it off for the default free view.

Options starts with all five sections collapsed. Open Data to reach Rescan card
and its child ROM report row. Section expansion is remembered while the app is
running; restarting collapses the sections again.
