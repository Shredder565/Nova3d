# Changelog

Newest first. Version numbers are the published build numbers of NOVA 3D (formerly Just3D).

> Versions 1–67 were built over many early steps and per-version numbers were not recorded, so they are grouped at the bottom. Every version from v68 on is listed individually.

## v253

- Multi pick now works with edges and faces as well as points. The move, rotate or scale handle sits right on what you just picked and used to swallow the next click beside it. Now a click always picks what is under the mouse, and only a drag uses the handle. The yellow extrude arrow works the same way.
- A click that shakes a little no longer nudges the point, edge or face you clicked.
- New tool: Multi Move (key D), with its own button in Modeling tools and in Transform. One handle does it all: arrows or the inside of the circle move, rings rotate, the small colored boxes stretch one way, the white corner box makes everything bigger or smaller.

## v252

- Extrude keeps the size and shape of what you extrude. The selected faces move straight out as one piece and stay an exact copy, where curved parts used to fan out and get bigger. Two separate patches (left and right hand) each go their own way.
- The Extrude window has a new switch, Keep size and shape. Turn it off for the old way.
- Faces that go all the way round something (a band round an arm) have no single direction, so they still push outward.
- Extrudes in projects you saved earlier look the same as before.
- The Move handle has a disc around it, and you can drag from anywhere on the disc. Near an arrow it moves along that arrow, on a small square it moves in two directions, everywhere else it moves freely.
- A plain click on the disc still picks the point, edge or face under it. Shift and Ctrl work as before.

## v251

- The ten numbered tabs moved out of the bar across the top into a small window of their own at the top of the left column, two side by side and five rows down. The window stays in place while the tools under it scroll.
- Long tab names are shortened to fit (Transform, Modeling, Render, Experim.). Point at a tab to see its full name.
- The two 3D windows are taller, because the old tab bar is gone.

## v250

- New button in the Experimental and proprietary tab: **Line Up Front and Side**. It finds the front figure and the side figure in your rotoscope pictures, gives both the same height, and then moves the inside of the side drawing up or down so the chin, mask, chest plate, belt and knee pads sit at the same heights as in the front drawing.
- Why sizing alone never worked: the front and side views of one character are usually drawn with those features at slightly different heights, so no single size can make them all meet.
- A panel shows both drawings side by side with one line per feature. Drag a line on the front half to move it, or on the side half to slide the side drawing under it. Add and remove lines, find them again, or go back to the original pictures.
- The same lines are drawn across the front and side windows while the panel is open.
- The front picture keeps its size. The side picture keeps the depth you placed it at.
- Works with one sheet that holds all views (if only one window has a picture, the other view is taken from the same sheet) or with separate front and side pictures.
- The lined-up picture and its lines are saved with the project.
- Modeling tools: Tools and Soft select are now at the top of the list. The Slide, Spread and Duplicate Face buttons are gone.
- Buttons you put on My Shelf, and floating palettes, stay the right buttons when the shelves are rearranged.

## v249
- **Clean spaces lines evenly and keeps the shape.** Every point slides along its own lines until the gaps on both sides match, and always stays on the original surface. The old Clean also smoothed the surface, which changed the shape; the new one does not.
  - Corners stay put. Sharp edges, open borders and colour borders only slide along themselves, so clusters keep their outlines. No points or faces are added or removed.
  - A flat box stays exactly flat and square, and a ball stays round. The result is compared with the original, and points are held closer to their old places wherever the shape would change by more than about an eighth of a face.
  - A model that is the same on both sides stays the same on both sides.
  - With points, edges or faces selected, only those move. Pressing Clean again makes the lines straighter.
  - Takes about 5 seconds on a 10,000-face model and about 18 seconds on 59,000 faces.
- Projects cleaned in older versions load as they were. A project cleaned in v249 needs v249 or newer.

## v248
- **Hide rotoscope** and **Unhide rotoscope**: two new buttons under Rotoscope in the Select panel. They hide or show the rotoscope pictures in every window at once. The pictures stay loaded and keep their place and size, and the hidden state is saved with the project.

## v247
- **Fixed: cluster colours getting mixed up when lines are added.** When a face is split, its extra pieces were named only by their position. A face cut by one line and then cut again could give two faces the same name, and from then on one face could receive the other's colour, cluster, hidden mark or shell. It showed up after adding a line, painting one side, and adding more lines. Piece names now include the history step that made them, so they cannot repeat. Affected Loop cut, Add loop edge, Add lines, Knife and Subdivide, in every version checked back to v243.
- **Fixed: Smooth preview on a big model drew some faces in other faces' colours** (display only, v244 to v246).
- A model whose colours are already mixed up is loaded as it is; it is not repaired. Ctrl+Z back past the lines restores the colours exactly; otherwise use a save or auto save from before, or repaint.
- File formats unchanged.

## v246
- **Fixed: mirrored points in perspective.** Points, edges and lines that were behind the camera were drawn anyway, flipped through the centre of the window, and could even be clicked. Nothing behind the camera is drawn or selectable now; edges, faces, the grid and rotoscope pictures are cut cleanly where they pass behind it. This holds with and without the graphics card.
- **Fixed: slow response on a 12,768-face model.** Two causes:
  - The Explorer panel recounted face colours in a way that grew with the square of the face count: 1.4 to 3.7 seconds on every click on a model with one large painted region. It now counts in one pass.
  - Fast drawing for big models started at 30,000 faces; it now starts at 10,000.
  - On the test file (times in a test browser without a real graphics card): clicking a point 1.5 s → 0.02 s, releasing a dragged point 1.3 s → 0.02 s, undoing a move 2.7 s → 0.03 s, extrude 3.8 s → 0.15 s, opening the file 4.7 s → 0.28 s, turning the view 0.10 s → 0.009 s per frame (0.19 s → 0.027 s in point mode).
- **Bigger scenes**: ten copies of that model (128,000 faces in ten objects) turn at 0.05 s per frame instead of 0.38 s; fifty copies (640,000 faces) at 0.26 s instead of 0.77 s.
- Changed: rotoscope pictures no longer disappear in perspective when part of them is behind the camera; models of 10,000 to 30,000 faces show the "Big model" status line.
- Still slow: fifty-object scenes of this size are not yet smooth (0.26 s per frame, 0.3 s per point click); objects outside the view are still processed; models under 10,000 faces, and models with a picture skin, hidden faces, opacity below 1 or Wireframe mode, still use the older drawing; Smooth preview on a model this size takes about 0.15 s.
- File formats unchanged.

## v245
- **Tools that big models refused in v244 work again**, and fast (59k model, old slow path → now):
  - **Add loop edge**: hover 0.40 s → 0.011 s, adding the edge 0.9 s → 0.12 s. It now also works on the 179k model (about 0.35 s per edge), where it used to be refused.
  - **Weight painting**: 0.42 s → 0.07 s per brush move; works at 179k (0.22 s per move).
  - **Coloured Loops display**: redraw 0.54 s → 0.026 s; works at 179k (0.07 s), where it used to fail.
  - **Point dots**: every visible point is drawn again (by the graphics card), also on 60,000+ models.
  - **Box-selecting objects** and **hidden-line filtering of selected edges** behave as on small models.
  - Sculpt adding detail under the brush was never available above about 5,000 faces in any version; the message now says so.
- **Less waiting on the 179k model**:
  - **Auto save** no longer freezes the app: longest pause about 0.03 s (was 0.65 to 0.8 s). The work is done in small slices and unchanged objects are not rebuilt.
  - **Save**: 0.44 s → 0.31 s the first time, 0.03 to 0.18 s after that.
  - **Extrude**: about 0.8 s → about 0.45 s.
  - **Releasing a dragged point**: 0.19 s → 0.06 s.
  - **Undo of a move** 0.16 s → 0.09 s, **undo of an extrude** 0.18 s → 0.09 s, **loading a project** 0.86 s → 0.63 s.
  - The fast redraw between clicks now also works when small objects sit beside a big one.
  - **Without a graphics card**: dragging a point on the 59k model 0.6 s → 0.08 s per move.
- Still slow: extrude on 179k faces is not instant (a new face selection needs one pass over the whole mesh); without a graphics card a single change that is not a drag or a camera move is still a full redraw (0.7 s at 59k, 2 s at 179k).
- In single-window layout the hidden window is redrawn a moment later instead of at once. File formats are unchanged and saved text is byte-identical.

## v244
- **Bigger models without the slowdown.** Measured on all-quad turtles of 58,879 and 179,064 faces (times are per step, in a test browser without a real graphics card, so a real card will be faster still):
  - **59k model**: turning the view went from about 0.23 s per frame to 0.002 s; clicking or dragging a point from about 0.7 s to 0.02 s; clicking an edge or face, selecting an edge loop and painting faces from 0.4-0.9 s to about 0.02 s; memory peak from 848 MB to 333 MB. The cause was that the fast "big model" drawing only started at 60,000 faces and this model has 58,879. It now starts at 30,000.
  - **179k model**: clicking and dragging points, edges and faces is 3 to 6 times faster (for example dragging a point 0.16 s to 0.035 s per mouse move).
  - Turning, panning and zooming redraw only the window you are in, and reuse the hidden-surface work between clicks when only big models are on screen.
  - Loading a saved project with a big model is up to 3 times faster.
  - **Without a graphics card**, big models are drawn as a sample of faces while the view turns (about 0.09 s per frame instead of 0.7 to 2 s) and in full when you stop.
- **Guard rails instead of freezes**:
  - An OBJ of more than 1,000,000 faces is not added straight away: Rebuild as mid poly opens with the file already chosen. Opening the same file again within 3 minutes loads it as it is.
  - An OBJ of 300,000 faces or more opens with a note that Rebuild as mid poly can make a lighter model.
  - Smooth preview on a model too detailed for it now says so instead of claiming it was applied.
  - When old undo steps are dropped to save memory on a very large scene, a message says so once.
- **Rebuild as mid poly**: Faces now goes up to 250,000 and Detail kept up to 640. With Faces 240,000, Detail kept 640, Symmetric off and Finer thin parts off, the 1.4 million triangle turtle gives 179,064 quads in about 15 seconds.
- **Changed for models of 30,000 to 60,000 faces** (they now behave like 60,000+ models): Add loop edge and weight painting are refused with a message, Sculpt no longer adds detail under the brush, the coloured Loops display is off, above 25,000 visible points the dots are drawn as a sampled set, and box-selecting an object needs its centre inside the box. Loop cut, loop and ring selection, extrude, paint and undo give the same results as before.
- Still slow: extrude on 179k faces takes about 0.8 s; saving a 179k project takes about 0.4 s and auto save about 0.7 s (19 MB file); without a graphics card any change other than moving the camera is a full redraw (0.7 s at 59k, 2 s at 179k); above about 700,000 faces extrude, save and load take seconds.
- File formats are unchanged: projects open both ways between v243 and v244.

## v243
- **Rebuild as mid poly** (Rotoscope tab): turns a detailed model into one clean mid-poly quad model. The detailed model supplies the shape; the loop-following mesher from Build from pictures supplies the lines. This is the accurate route when you have a high-poly model of the character (a sculpt, or the output of a picture-to-3D service) that is too heavy to use.
  - **Source**: an OBJ file you pick (read in pieces straight into memory, so a 145 MB / 1.4 million triangle file works without becoming a scene object), or the selected objects.
  - **Result**: one closed all-quad object in the same place, size and orientation as the source, one undo step. Rebuilding again replaces the previous untouched result.
  - **Options**: Faces (default 9,000), Detail kept, Smoothing, Symmetric (averaged with one-sided parts kept, plain average, or one half mirrored), Follow gaps and folds, Finer thin parts, Crisp creases, Picture skin, Hide the detailed objects.
  - **Accuracy on the 1.4 million triangle turtle at 8,976 quads**: average distance to the detailed surface 0.14% of the model's height one way and 0.19% the other (95% of the surface within 0.9%). Measured the same way, Build from pictures was about 1.5% away from that model. Time 6 to 7.5 seconds; memory peak about 390 MB.
  - **What survives at 9,000 faces**: muscles, belt as a raised band with its buckle disc, arm, wrist and knee bands, the shell rim overhang, the plastron edge and segments, the mouth line, fingers and toes as separate shapes. The buckle letter, eyes, headband relief and shell plate grooves need about 15,000 to 20,000 faces.
  - Known limits: thin sheets (bandana tails) come out ragged, and with Symmetric on they appear on both sides; gaps narrower than about half a cage box are bridged; a source with holes is refused; the page is unresponsive for 3 to 5 seconds while meshing. Follow gaps and folds trades some line regularity for accuracy (85% of points have four edges, 92% with it off). The Windows app's file path for very large OBJ files is untested.
- Build from pictures is unchanged (same points and faces on the test sheet).

## v242
- **Build from pictures: clean lines, symmetry and layered parts.** Same command, new result. On the turtle test sheet: 8,984 quads, closed, about 4.5 seconds, outline match 95.2% front and 94.9% side (was 94.8% / 94.4%).
  - **Lines that follow the body**: the model is now made from a coarse cage of boxes that is split twice and laid onto the volume, instead of a staircase grid. Points with exactly four edges went from 59% to 96%, there are closed edge loops around the arms, legs, torso, neck and head, and the odd points sit mostly at junctions (shoulders, crotch) and where face sizes change. No edges with more than two faces, no folded faces.
  - **Symmetric** (on by default): the centre plane is found from the front figure and the model is built as exact mirrored halves.
  - **Finer thin parts** (on by default): hands, bandana tails and the front of the feet get faces half the size, inside the same Faces budget, with a clean ring where the size changes (around each wrist). Turn it off for the cleanest loops.
  - **Layered parts** (slider, 0 = off): the drawing's colour regions and inner lines are read from the front, side and back views, and what lies on the body becomes real geometry: the shell as its own dome whose rim overhangs the body, the plastron as a front plate with its segment lines pressed in, the belt as a ring all the way round with its buckle and knot, and the arm, wrist and knee bands as raised rings. **Band height** sets the least a band stands out; **Creases** sets how deep inner lines are pressed in.
  - Part ends (top of the head, soles) now reach the drawn outline instead of being rounded short.
  - Known limits: fingers do not separate, because the pictures show the hand as one block plus a thumb; toes are too small in the drawing to come out; the edges of the layered parts are softened and a little wavy at 9,000 faces because the lines do not yet run along them (they are clean at 20,000); the headband is only a faint ring; the shell needs the back view. Tested on the turtle sheet only.

## v241
- **Build from pictures** (Rotoscope tab): makes one new model straight from the front and side pictures, with no rough shapes. It follows the steps the picture-to-3D services use, without their trained model: several views in, a solid volume first, then a quad mesh at a face budget, then the pictures as the skin.
  - **How it works**: each picture's figure is turned into a map of how far every point is from the outline, relative to the thickness of the part it is in. The front and side maps are combined into a solid with rounded cross-sections, and the solid's surface is meshed as a grid of quads.
  - **Arms and other sideways parts**: parts that stick out sideways in the front picture (arms, bandana tails) are split off and built on their own, as round tubes at the depth of the neck, or shaped by the side picture where it shows the same part (the tail behind the head). The body under them keeps its own rounded outline.
  - **Mid poly**: the Faces slider starts at 9,000 (2,000 to 30,000). Roundness sets how round or square the model is when cut across; Smoothing relaxes the grid.
  - **Picture skin** is switched on for the new model, with the side picture turned the right way round by comparing its colours with the front picture.
  - **Hide the other objects** (on by default) hides the rest of the scene so the new model is not drawn through your rough shapes. One Ctrl+Z undoes the build and brings them back. Building again replaces the model built just before.
  - On the turtle test sheet: 9,108 quads in about 1.3 seconds, closed surface, outline match 94.8% front and 94.4% side (the test target leaves out the bandana tails, which this model includes).
  - Known limits: it needs a drawing on a plain background with the front and side figures lined up; it is one fused mesh with grid-like lines, not clean edge loops for animation; fingers are too thin for mid poly and come out as mittens; faces no picture sees (tops of arms) get a nearby colour and look patchy.

## v240
- **Fit to picture, closer to the drawing** (rounded-box turtle test: outline match 96.7% → 97.9%, lines straighter and more even).
  - **Mid poly by default**: the Lines slider now starts at 28 for rough shapes (about 8,600 faces on the nine-box turtle; was 20, about 4,300). Set it lower for low poly or higher for more.
  - **Shapes**: outlines follow the picture more tightly at the ends of each part (head top, chin, feet, hands), the two pictures agree better where parts meet, and added lines are spaced more evenly.
- **Picture skin, cleaner**:
  - **Hidden parts no longer get the wrong picture**: a face that is covered by another part in its best picture (the chest under the chin, the body behind an arm) takes the next picture that really sees it, or a matching colour from its neighbours.
  - **Seams**: the front and back pictures reach further round the model, the two best pictures are blended across the join, and the side-view eye no longer shows up as a third eye in three-quarter views.
  - **Soft shading**: skinned models are shaded smoothly across faces instead of face by face, so the drawing is no longer cut into light and dark strips.
  - **Smooth preview keeps the skin.**
  - Faces no picture can see (tops, undersides) take the nearest picture colour instead of leftover paint.
- Known limits: the side picture's shoulder disc still shows faintly on the body beside the arm; fingers and toes are drawn by the skin, not modelled; Smooth preview with the skin is slow on large models.

## v239
- **Picture skin**: the pictures themselves are laid over the fitted model as a texture, so a low-poly model shows the drawing's full detail (eyes, mouth, belt buckle, plastron lines, shell plates). Faces that face the front take the front picture, faces that face left or right take the side picture, and faces that face the back take the back view when the sheet has one. Where a picture can't cover a face it keeps its own colour.
  - On by default in the Fit window for unpainted shapes, and part of the same undo step. A **Picture skin** button on the Rotoscope tab switches it per selected object afterwards.
  - It is a live projection: nothing is stored per point, so if you move points the picture stays put like a slide projector. It is saved with the scene, and hiding the rotoscope picture doesn't switch it off.
  - While you drag, the skin is drawn as plain colours on machines without graphics-card drawing, and comes back when you let go.
- **Back view from the sheet**: when the picture holds a back view (found by matching its outline against the mirrored front view), it is used for the skin of back-facing faces and for Colour from picture on the back, in place of the banded fallback colours.

## v238
- **Fit to picture** now uses both pictures in one press. When the window has a front and a side picture, Fit turns to each in turn and fits them together, in one undo step. Each object takes its lengthwise lines from the picture it looks longest in and only its widths from the other, so the second picture no longer spoils the first. The side picture is looked at from whichever side the model covers it best.
- **Colour from picture** (on by default for unpainted shapes): after the fit every face is painted with the picture's colour at that spot, from the window it faces. Colours are snapped to a small palette taken from the picture, so each area is one exact colour and the Cluster picker can select it. Faces on the far side take the colour at the object's outline. A model with your own paint is left alone unless you turn it on.
- **Follow picture lines** (new slider): the cross loop nearest to each line the picture has across an object (the edges of a belt, a headband, a knee or wrist band) is put exactly on it, and the loops between stay evenly spread.
- Parts now meet: an end that runs into another selected object (a leg into the body, a leg onto a foot) carries on until it touches it.
- Pressing Fit again on a model that hasn't changed does nothing and says so.
- Fixed: moving a slider in the Fit window or the Extrude window raised an error in the background.

## v237
- **Fit to picture** rebuilt so the result is a regular grid that follows the drawing.
  - Each object is now read as a stack of straight slices across its long direction. Every slice is moved and stretched so its two ends land on the drawing's outline, and each point keeps its place inside its slice. Lines stay lines: no more wavy or bunched loops.
  - **Even spacing**: the cross loops are spread evenly between the two ends. **Straighten**: loops that run across the object become straight.
  - **Lines**: when an object has too few lines to follow the drawing, whole loops are added through the middle of its widest bands, so the grid stays even (replaces the old "add loops where the error is biggest", which bunched lines up). They are stored as one "AddLines" step.
  - Parts you haven't modelled are left alone: outline further away than **Reach** is ignored, and so is anything attached by a short stretch that sticks out (a bandana tail). A shape that is already close only uses outline about as far away as its typical gap.
  - Where an object ends inside the figure (a leg under the body), it keeps its own end.
  - Objects seen end-on in the window (an arm in the side view) are skipped.
  - Long sideways objects (arms) are sliced the other way.
  - A painted model starts with Lines, Even spacing and Straighten at 0, because those rearrange its lines.
- The window's sliders are now Pull, Reach, Lines, Even spacing and Straighten.

## v236
- New **Fit to picture** (Rotoscope tab): pulls the selected objects onto the rotoscope drawing in a Front, Side or Top window. First version.
  - It separates the drawn figure from its plain background, then slides each object's outline points onto the figure's outline. Only the two directions you see in that window change, so the depth stays as modelled.
  - The rest of each object follows smoothly. A point that would jump into a part you haven't modelled (an arm, a bandana tail) is held back, so no spikes.
  - Selected objects share the figure: each takes the part nearest to it, so the head stops at the neck and the body at the legs.
  - Where the outline can't follow the drawing, it adds whole edge loops (up to the "Add loops" setting per object) and fits again.
  - It finishes by evening out the line spacing (the Clean step), and it's one undo step.
  - The small window has **Pull**, **Add loops** and **Even lines** sliders. Fit the front window first, then the side.

## v235
- **Auto save** (File tab, on by default): every 5 minutes, in the background, when there are unsaved changes. It never runs in the middle of a drag.
  - A file that has a place on disk (after Save As or Open in the Windows app, or a file you picked in the browser) is saved right where it is.
  - A file that was never saved gets a recovery copy instead: in the Windows app's auto-save folder (%LOCALAPPDATA%\Just3D\autosave), or in the browser's own storage.
  - **Recover** (File tab) opens the recovery copy.
  - Press **Auto save** to turn it off or on. The choice is remembered.

## v234
- Windows app: **Save As** now opens the real Windows Save dialog and remembers the full path you picked. **Save** then writes straight back to that same file in that folder, not to Downloads. Files are written through a temporary file, so a failed save never leaves a half-written project.
- Windows app: **Open** uses the Windows Open dialog too, so a file you open is saved back where it came from. The same goes for a file opened by double-clicking it or dropping it on the program icon.
- A Maya .mb file is never overwritten: Save asks where to put the .obj.
- Save As starts in the folder of the current file.

## v233
- Extrude now opens a small **Extrude window** in the viewport, which you can drag by its title.
  - **Distance** slider: how far the faces come out. Under it are **X / Y / Z / World** buttons. With none picked, faces extrude along their own direction, as before. Pick X, Y or Z to push them straight along that axis. **World** uses the scene's axes; off, it uses the selection's own axes, where Z is the way the faces point.
  - **Scale** slider: grows or shrinks the extruded faces around their centre. Under it are **X / Y / Z / World** buttons that choose which axes get scaled (all three by default).
  - **OK** (or ✕) keeps the extrusion, and **Cancel** removes it. Every change is undoable, and the settings are saved with the extrude step.
- Old scenes extrude exactly as before.

## v232
- Multi pick fixes:
  - A click that just missed an edge or a face (or landed between them) started a tiny box, and that cleared the whole selection, even with Multi pick on. Now a missed click keeps the selection, just as holding Shift does.
  - Pressing on a face, edge or point that's already selected and dragging it moves the whole selection instead of dropping that item. A plain click on it, without dragging, still drops it.

## v231
- Undo and redo are much faster on models with a long history. They used to recompute every step from scratch (about 3 seconds per undo on the turtle in testing). Now they keep the computed result of every unchanged step and only recompute from the first step that differs, so each undo takes under 0.1 seconds. Results are checked to be identical to a full rebuild.

## v230
- Eyedropper: the picked colour now always updates the Brush colour swatch in the shelf right away. Ctrl+click with the Paint brush (the quick eyedropper) used to change the paint colour without updating the swatch, so it looked broken. It now updates the swatch and says which colour it took.
- Eyedropper in the right-hand window now takes the face's exact colour too, not the shaded pixel.

## v229
- **Multi pick** moved to tab 3 (Modeling tools, under Components) and removed from Coloring and tab 2. It now stands in for holding Shift everywhere you select: points, edges and faces, box selection, loops, double-click rows, the cluster picker, objects in the outliner, and clicking empty space (it no longer clears the selection).

## v228
- New **Multi pick** button (tab 2 next to Faces, and tab 4 Coloring). While it's on, every click adds a face, point or edge to the selection without holding Shift. Clicking a selected one again drops it, and a box drag adds to the selection. Press it again to turn it off.

## v227
- Coloring tab: new **Select faces** button. Click or drag across faces to add them (Ctrl+drag removes, drag on empty space for a box). Then press **Paint selected** to colour them all at once. It's one undo step.
- Coloring tab: new **Eyedropper**. Click a face to take its exact colour, or click anything in the viewport (the rotoscope image too). It replaces the browser picker's eyedropper, which doesn't work inside the app. Esc cancels.
- The old Paint tool is now labelled **Paint brush** on the shelf.

## v226
- Loops: a "Loops on · click or Esc to turn off" button now shows at the top of the viewport while Loops is active. Esc also turns Loops off (you stay in Edges mode).
- Loops: while active, only the loops and their points are shown. The object's own wire and the straight cage lines are hidden, and selected loops are drawn as curves only.
- Deleting loops: a leftover 2-line point between two quads now joins them into one quad, instead of leaving a triangle. Scenes saved before keep their old result, so colours don't shift on load.

## v225 — Loops drawn as curves
- **Loops** now turns on Smooth preview by default and draws every loop as a smooth curve lying on the rounded surface, instead of straight cage lines. Hover, selection and clicking all follow the curves. Turn Smooth preview off to see the straight cage lines again; it then stays off for that object.

## v224 — Loops, Slide, Spread, Smooth preview
- **Loops** (Modeling tools): shows the model's lines as whole edge loops, each in its own color. Hover a line to light up its loop, click once to select the whole loop (Shift adds, Ctrl removes). **Delete** removes the selected loops: the quads on both sides join, and the leftover points are removed, so the model stays all quads with fewer polygons. The gizmo moves, rotates and scales selected loops.
- **Slide:** with loops selected, drag in the viewport to slide them along the surface toward the next loop. The shape doesn't change.
- **Spread:** spaces the selected loops evenly between their neighbouring loops.
- **Smooth preview:** shows the low-poly model as a smooth, rounded surface (like Maya's 3 key) while you edit the cage. In edit mode the cage lines are drawn over it. Only the display changes, and clicks and colors still go to the cage faces. Press it again for the plain view. The setting is kept with the object (undo, save).
- Deleting edges anywhere now also removes points left in the middle of a joined polygon's side.
- Tested: on a 576-face sphere, deleting one loop gives 552 quads. On the turtle, 260 loops are found in about 1 s.

## v223 — Clean simplified: even, smooth lines
- **Clean** now only moves points and never adds or removes them. Crooked lines are evened out and smoothed so they follow the surface like the lines on a sphere, evenly apart. Small lumps are smoothed away while the overall shape stays. Sharp creases, open borders and color outlines are kept.
- With points selected, only those move, and the selection stays. Pressing Clean again makes it stronger. The Clean card has **Even spacing**, **Smooth shape** and **Straighten** sliders.
- The earlier all-in-one cleanup (finish dead ends, everything to quads, untangle fans) is now the **Quad fix** button next to it. Files saved with it before open exactly as they were.
- Test, a 4×4×6 quad sphere made crooked and lumpy: line bend went from 26° to 4°, spacing variation from 0.31 to 0.15 (a perfect cube-sphere is 0.19), and lumpiness about halved, at the same size. On the TMNT turtle: bend went from 7.6° to 4.8°, and points moved about 0.001 on a 4.2-unit model.

## v222 — Clean, round 4: all quads, free points gone
- **All quads:** a leftover 6-sided face that could not be cut cleanly is now cut along its shortest chord. The turtle comes out at 4,396 quads, with no triangles and no other shapes.
- **Free points deleted:** points that are no longer part of any face are removed. A point inside the surface with only two lines is removed even where the two quads around it have different colors; the merged quad keeps the bigger one's color.
- **Fewer faces that look like triangles:** where a line ends at a color outline, the end point may now move off the outline a little, so its quad gets a real corner instead of a flat 180° one. Where a crease or outline turns a sharp corner, the corner stays put. On the turtle, quads with a flat corner went from 49 to 31 out of 4,396.

## v221 — Whole-line selection, fewer triangle-looking faces
- **Double-click selects the whole line:** in edge mode (and the point-row selection), a loop no longer stops at the first point where 3 or 5 lines meet. It carries on along the line that continues most nearly straight (within 35°), and follows open borders. On the cleaned turtle, sampled loops average 94 edges instead of 83, and 47 of 240 go all the way around instead of 29.
- **Fewer faces that look like triangles:** a quad looks like a triangle when a line ends at a point lying on another straight line, making a 180° corner. Clean no longer straightens such points (3-line points and leftover 2-line points on creases, borders or color outlines) onto the line. They stay where you modeled them. On the turtle: 44 such quads instead of 49 (the original had 22). There are no real triangles.

## v220 — Clean, round 3: straight, smooth lines
- **Straighten:** Clean now turns lines toward true up-down and left-right along the surface while spacing them evenly. Points are still put back on the original surface, so the shape doesn't change. There's a **Straighten** slider (0–1) in the Clean card next to Even spacing.
- Points on creases, borders and color outlines now take part in straightening: they move along their line, so lines crossing them straighten too, and eye outlines keep their shape.
- Sharp creases now start at 50°. 35° caught too many soft folds and held lines in place.
- More smoothing passes by default.
- On the TMNT turtle: the average sideways bend of a line where it passes a point went from 7.6° to 4.9° (worst 10%: 16.1° to 11.6°). The average lean from up-down or left-right went from 8.5° to 7.2°.

## v219 — Clean, round 2: no fans, color shapes kept
- **Fans removed:** when Clean cut big faces into quads, it could run several lines from one point, making fans where 6–8 lines meet. New lines now avoid crowded points. A new step also eases any point with 6 or more lines, moving one line at a time to a neighbour until no point has more than 5. This includes fans that were already in the model, like the one on the turtle's face. On the turtle: 28 fan points before, 0 after.
- **Folds removed:** a point inside the surface with only two lines, where two quads are folded around it, is removed and the two quads become one (26 on the turtle).
- **Color shapes kept:** borders between face colors, like eye outlines and bandana edges, are treated as feature lines that only slide along themselves. Even spacing no longer turns a round eye into a square. Quads of different colors are never merged.
- **Ridges kept:** edges that fold more than 35° (previously 55°) count as creases, so softer ridges like the bandana edge aren't flattened.
- **Even spacing** in the Clean card now goes up to 2 for extra passes.

## v218 — Clean
- New **Clean** button (Modeling tools, next to Relax). It does three things, in order:
  1. **Dead ends and tidying:** lines that stop inside a face are carried straight across to finish their connection. Points sitting on top of each other are merged, and broken or duplicate faces are removed.
  2. **Everything becomes a quad:** neighbouring triangles are joined, and odd-sided faces are paired by running a new line through the quads between them. Faces with more than 4 sides are cut into quads, continuing the lines that end at their rim.
  3. **Even spacing:** points slide over the surface until the lines are evenly spaced, then are put back on the original surface so the shape doesn't change. Open borders and sharp creases only slide along themselves.
- With points selected, only those are re-spaced. Set Even spacing in the Clean card, or press Clean again for more. Undo, colors, clusters and hidden faces all follow.
- On the TMNT turtle (4,228 faces, 35 triangles and n-gons, crowded lines on one side), it gave 4,420 quads with 1 face left over. Quad stretch, long side ÷ short side, went from 1.96 to 1.65 (median) and from 4.96 to 2.66 (worst 10%). Every point stayed on the original surface. It took about 1.5 s.

## v217 — Render with wireframe
- Render 2K tab: new **Render 2K · Wireframe** button. It makes the normal shaded GPU render (lighting, shadows, face colors) with every polygon edge drawn over the model as a thin dark line.
- Only real polygon edges are drawn, not the hidden triangle diagonals, and edges on the far side of the model stay hidden. Lines keep the same width at any distance. Use Show Render and Save Render as usual.

## v216 — Smaller transform gizmo
- The Move, Rotate and Scale gizmo is about 40% smaller (arrows 44 px instead of 70), with smaller arrowheads, center square, plane squares, labels and rotate rings, so it covers fewer points.
- It's only grabbed on its center square, its plane squares and the outer part of each arrow. A click on a point near the middle of an arrow picks the point.

## v215 — Removed Multi-Cut and Round buttons
- Removed the **Multi-Cut** and **Round** buttons from the Modeling tools shelf.

## v214 — Choose which window's rotoscope to change
- Rotoscope tab: new **Modify: Window 1 / Window 2** choice (window 1 is the left window, window 2 the right). Load image, Move / Scale, Visible, Remove, Scale rotoscope and the Opacity, Size and position sliders all act on the chosen window's image. Before, they acted on whichever window you last clicked in.
- **Scale rotoscope** now resizes the chosen window's image to match the other window's: same height for front and side views, lined up. Fixed: it used to use the last-clicked window as the reference, so choosing it from window 1 could leave window 2 unchanged.

## v213 — Choose which holes to fill, Relax, Scale rotoscope
- **Fill Hole** with nothing selected now opens a picker: every open hole is outlined in orange (yellow under the mouse). Click the holes you want filled, one at a time. Esc, right-click or Fill Hole again ends it. With points or edges selected on a hole's rim, it still fills just those holes.
- **Relax** (Modeling tools, next to Smooth): softens sharp edges by moving points only. No lines or faces are added, so edges stay straight while corners get gentler. It doesn't shrink the model. Open borders, like the middle line of a half model, stay in place, so mirroring still lines up. With points or faces selected, only those relax. Press it again for more, or set Strength in the Relax card.
- **Scale rotoscope** (Rotoscope tab): makes every rotoscope image the same size as the one in the window you're working in, lined up on the shared direction (front and side share height). Your front and side views match exactly.

## v212 — Renders show the whole model
- Fixed: Render 2K (GPU) and Ray trace (CPU) put the floor at a fixed height (1.3 below the center). Models that reach lower than that were cut off by the floor: in perspective only the part above the floor showed, and from straight on the floor appeared as a grey band across the model. The floor now sits just under the lowest point of the scene, so the model stands on it with its shadow, and it grows with big scenes.

## v211 — Paint rebuilt: colors follow their faces
- Face colors are now tracked automatically. Every face carries an identity through the whole modeling history. Whenever a tool adds, removes, splits or reorders faces, colors (plus hidden faces, clusters and shells) move to where each face went. No tool has to remember to do it any more, so a newly added tool can't scramble colors.
- Split faces: when a face is cut (Loop cut, Insert edge loop, Add loop edge, Add vertex, Knife, Subdivide), every piece starts with the original color, and each piece then keeps its own color if you repaint it.
- Extrude, Bevel, Subdivide and Delete edges/points now report where their faces came from, so their colors are exact too.
- Undo and redo restore colors exactly.
- No preset colors anywhere: only the colors you add with Add color.
- Tested: 60–150 random steps of Loop cut, Add vertex, Add loop edge, Group weld, Delete, point moves, painting and undo with every face painted a different color. 0 faces changed color wrongly; the previous version got 7–58 wrong on the same sequences.

## v210 — Paint always paints
- Fixed: the Paint tool did nothing when the Cluster picker was still on, or when the rotoscope was still selected (clicks went to the picker or moved the image instead). Choosing Paint, or any other tool, now turns the Cluster picker off and lets go of the rotoscope. While painting, clicks always go to the paint.

## v209 — Colors stay put when welding
- Fixed: Group weld, Merge to center, Collapse, Weld and Target weld could shift face colors. When a weld removed a few collapsed faces, every face after them was renumbered but kept the old numbers' colors, so skin, mask and plastron colors slid onto the wrong faces. These tools (and Delete) now carry each face's color, hidden state and cluster along with it.

## v208 — No preset colors
- All preset color swatches are removed: brush, object, the object panel and the right-click menu. Every swatch row now shows only the colors you add with **Add color** (Coloring tab), and they're kept between sessions. Right-click any of your colors to remove it. Until you add one, the brush row says how.
- Tested undo and redo on 16 modeling commands with painted faces: colors come back exactly at every step.

## v207 — Paint selected uses your brush color
- Fixed: Paint selected always painted red. It read a separate color box in the face panel that reset to red whenever the panel redrew. It now uses the brush color from the Coloring tab, and the panel's color box always matches the brush color (changing either changes both).

## v206 — Scenes always open
- If a file's step-by-step history can't be rebuilt for any reason, NOVA now opens the finished shape saved in the file (colors and rotoscope included, history flattened) instead of refusing it.
- A problem with the rotoscope or with the first redraw no longer stops a file from opening.
- If a file still can't be opened, the message now says what failed instead of just "not a valid scene".

## v205 — Rotoscope gizmo moves the image
- Fixed: with two windows open, the rotoscope gizmo and image didn't respond to dragging. Both windows shared one record of where the image sat on screen, so clicks were checked against the other window's position. Each window now keeps its own, and the arrows, the yellow square and the corners work in either window.

## v204 — Move gizmo on the rotoscope
- A selected rotoscope (Select > Rotoscope) now shows a move gizmo like the polygon Move tool. Drag an arrow to move the image only along that direction (X/Y in Front, Z/Y in Side, X/Z in Top). Drag the yellow square to move it freely. The yellow corners still scale it.
- The object's own gizmo is hidden while the rotoscope is selected, so the two can't be mixed up.

## v203 — Rotoscope never shows mirrored
- A rotoscope picture now always reads the right way round. Viewed from the opposite side (Left instead of Right, Back instead of Front, Bottom instead of Top), it used to show mirrored, so a character facing right in the image faced left in the other window. It now looks the same in every window.

## v202 — Select the rotoscope; each window has its own rotoscope
- Select panel (right side): new **Rotoscope** button under Object. Click it, then drag the rotoscope image in an orthographic window to move it anywhere. Drag a yellow corner to scale it. Click Rotoscope or Object again to finish.
- Each viewport window now has its own rotoscope. A new image still appears in both orthographic windows, but **Remove image** only removes it from the window you're working in. Saved files remember which window shows which image.

## v201 — Cluster picker, Add color, flat ortho view cube
- Coloring tab: new **Cluster picker** (as in Softimage). Turn it on, click any face, and every face of that color on the object is selected. Shift+click adds another color. Click the button again or press Esc to turn it off.
- Coloring tab: new **Add color** button. It adds the current brush color to the swatches and keeps it the next time you open NOVA. Right-click a color you added to remove it.
- The view cube in orthographic windows now faces straight on as a flat square instead of tilted.

## v200 — Files with Add Vertex open again
- Fixed: Add Vertex did not save where its new point sat along the edge. On reopening (and in some undo steps) those points were lost, later steps no longer lined up, and the file failed with "not a valid scene". This bug was already in v197.
- Add Vertex positions are now saved in files and undo history.
- Older files with this problem now open: NOVA tries to replay the history, and if the result doesn't match the shape that was saved, it loads the saved shape exactly (colors and rotoscope included, history flattened).
- If one history step can't be replayed, it is skipped instead of refusing the whole file.

## v199 — Back to v197
- Rolled back to exactly the program of v197 after reports that v198 would not open files and the viewport stopped responding. The v198 undo change is removed.

## v198 — Undo goes back one step per press
- Fixed: holding Ctrl+Z a moment too long (the keyboard then repeats the key), or a remote-desktop connection sending the key press more than once, made Undo jump back many changes at once. Ctrl+Z (and Redo: Y, Ctrl+Y, Ctrl+Shift+Z) now go exactly one step per key press; to undo several steps, press it several times.

## v197 — Matching orthographic windows, rotoscope in both
- When a window is **Orthographic**, it now has the same controls as the other one: the 3D view cube (drawn slightly turned so it reads as a cube, with Front/Right/Top on it) and the four **▲ ▼ ◀ ▶** arrows around it for top, bottom and the side views.
- **Rotoscope images show in every orthographic window**, not just one: each orthographic window shows the image for the view it is looking from (front, side or top), so two windows looking from the front both show the front image.

## v196 — Each window can be Perspective or Orthographic
- Click the name in the corner of either viewport window ("Perspective" or "Orthographic") for a small menu: **Perspective**, **Orthographic**, and **Show only this window** / **Show both windows**. So you can have two orthographic windows side by side (for example front and side), two perspective windows, or swap them. Your choice is remembered next time.

## v195 — AI Modeling (experimental): record how you model, let an AI plan
New in the **Experimental and proprietary** shelf: **AI Modeling…** and **Record Modeling**.
- **1. Record.** Pick a label (Character, Architecture, Prop, Vehicle, Creature, Other, or type your own), optionally a name, and press **Record**. Model as usual. Every new object, every command card (Extrude, Bevel, Insert Edge Loop, Smooth…), every batch of point moves and every object move is saved together with the command you used and what was selected (mode, how many, and where on the object). Press **Stop** (or Record Modeling on the shelf again).
- **2. Library.** Recordings are kept on this computer. **Replay** rebuilds a recording as new objects; **Apply** runs its steps on the selected object (works best when it starts from the same kind of object). **Export library…/Import…** saves or loads all recordings as a .json file, so you can back them up or share them.
- **3. Ask AI.** Choose a label, describe what to build ("a two-storey house with a pitched roof, four windows and a door") and press **Plan with AI**. Claude gets NOVA's step language, the list of NOVA commands and your recordings with that label, and returns a plan: create primitives, select parts (for example "the top faces"), run commands with settings, move and scale. The plan appears as editable text; press **Run plan** to build it. Ctrl+Z undoes it.
- **AI settings:** in the Windows app enter your Anthropic API key (kept only on this computer, never saved in your files); each plan is one request billed to that key. The model can be changed (default claude-sonnet-5-5). In the NOVA page on claude.ai no key is needed.
- This is a first version: plans are only as good as the step language allows (no curves or sculpting yet), and Apply/Replay of point moves only line up on models with the same points.

## v194 — Add Vertex and Group Vertex Weld on the Modeling shelf
- **Add Vertex** is back on the Modeling tools shelf (Tools group): click an edge to add a point on it.
- The Group Weld button is now labelled **Group Vertex Weld** (it merges the selected points into one).

## v193 — Symmetry Object X/Y/Z works after deleting half and mirroring
- Fixed: if the half you deleted was not cut exactly on the centre line (for example a box selection that took a column more or less), Mirror rebuilt the model around the cut instead of the object's centre, and **Symmetry: Object X** found no matching points while *View left/right* still worked. Choosing Object X, Y or Z now first moves the object's centre onto the model's own middle line (the model does not move on screen), exactly as View left/right already did, so both work.

## v192 — Mirror rebuilds a half model around its middle
- Fixed: after deleting half of a model and pressing **Mirror**, the copy was placed on the wrong side (against the far edge), so the model's middle was no longer on the X centre line and **Symmetry: Object X** found nothing to mirror. Mirror now puts the copy on the open, cut side, so the model is whole again around its middle and Object X symmetry works straight away. Models without an open edge mirror as before.

## v191 — Symmetry menu like Maya
- **New Symmetry menu in the top bar** (next to Record), with Maya's choices: **Off, Object X, Object Y, Object Z, World X, World Y, World Z, Topology** (plus NOVA's **View left/right**, the Symmetrize button's mode).
  - *Object X/Y/Z:* edits are mirrored across the object's own centre plane.
  - *World X/Y/Z:* mirrored across the scene's centre plane, wherever the object sits (also when it is turned by 90° steps).
  - *Topology:* NOVA finds the axis and middle plane the model itself is symmetric about (for example after Mirror) and mirrors across that.
- Picking a mode switches to Points mode; every point you move, rotate, scale, sculpt, cut or weld is copied to the other side. **"Symmetry: Object X"** (or the current mode) is shown at the top of the viewport while it is on, as in Maya.

## v190 — Round: turn a cube into a sphere
- **New Round button** (Modeling tools, next to Smooth). It splits the faces and pulls the model into a sphere: a cube becomes a round ball in one click. In the Round card, *amount* 1 = full sphere, 0.5 = rounded box, 0 = the original shape; *divisions* (0–5) sets how smooth the ball is. Painted colours are kept. Delete the card or press Ctrl+Z to undo.

## v189 — Box-select objects in Object mode
- **In Object mode, drag a box to select several objects:** press on empty space (or on an object that is not selected) and drag; every object the box touches is selected. Shift+drag adds to the selection, Ctrl+drag removes. A plain click still selects one object, and a click on empty space clears the selection.
- **All selected objects move together** (dragging any selected object, or the Move arrows/plane squares), like Maya. With the Select tool (Q) a drag always draws a box.

## v188 — Ctrl+D duplicates
- **Ctrl+D** duplicates the selected object, as in Maya (Shift+D still works too).

## v187 — Freeze and Merge back on the Modeling shelf
- **Merge** (Mesh group, after Combine; Alt+J): select two or more overlapping objects (Shift+click) and press Merge. They become one object: the polygons that end up inside the other object are deleted and the points along the seam are welded. (Combine still joins objects without changing them.)
- **Freeze** (Mesh group, after Smooth; Shift+F): bakes the history into a plain mesh and resets the object's transforms.
- The point-merging button is now labelled **Merge Points** so the two are not confused.

## v186 — Knife Area and Group Weld back on the shelf
- **Knife Area** and **Group Weld** are back on the Modeling tools shelf, in the Tools group after Multi-Cut.

## v185 — Modeling and transform tools rebuilt the Maya way
Studied from Maya 2026's Poly Modeling shelf and Move/Rotate/Scale tools.
- **Modeling tools shelf rebuilt to match Maya.** Only Free Draw and Soft Select were kept from the old shelf; everything else is new or redone, in Maya's order:
  - *Mesh:* **Combine** (selected objects become one object; points are not merged), **Separate** (every unconnected piece, or every object that was combined, becomes its own object, grouped), **Extract** (selected faces become a new object), **Mirror**, **Smooth**.
  - *Components:* **Extrude**, **Bridge** (two selected faces with the same number of corners are joined by a tube; add divisions in the Bridge card), **Bevel**, **Merge** (selected points closer than a threshold become one; the threshold is "distance" in the Weld card), **Merge To Center**, **Collapse** (each selected edge or face shrinks to a point), **Duplicate Face** (copies the selected faces into a new object), **Fill Hole**.
  - *Tools:* **Multi-Cut** (the knife), **Insert Edge Loop** (press on an edge, slide, release), **Target Weld**, **Free Draw**, **Soft Select**.
  - Removed from the shelf: Knife Area, Add Loop Edge, Add Vertex, Group Weld (now Merge To Center), Invert, Loop, Ring, World Draw, Object Draw, Duplicate object. Their shortcuts and the right-click menu still work. Symmetrize moved to Transform and scene (Component group, as "Symmetry"), Freeze to the Pivot group.
- **Keys like Maya:** W Move, **E Rotate, R Scale** (E and R were swapped before), Q Select. F8 object mode, F9 points, F10 edges, F11 faces (1/2/3 still work too).
- **Move manipulator like Maya:** besides the X/Y/Z arrows and the yellow centre square (free move in the screen plane), there are now three small plane squares between the arrows: drag one to move in that plane (for example the green one moves along X and Z, keeping the height). Moves are along world axes, Maya's default.
- **Navigation like Maya:** Alt+left-drag tumbles, **Alt+middle-drag pans**, **Alt+right-drag zooms** (the old right-drag orbit and middle-drag zoom still work).

## v184 — Fill Hole, H/U keys, Symmetrize fix
- **New Fill Hole button** (Modeling tools, after Bevel). Select points or edges on the rim of a hole (or a face next to it) and press Fill Hole: the hole is closed with a new polygon. With nothing selected, every open hole in the model is filled. Ctrl+Z undoes it; the new polygons are a FillHole card you can delete.
- **H hides, U unhides.** H hides the selected objects (or, in Points/Edges/Faces mode, the highlighted part); U shows everything hidden again. Undo is now Ctrl+Z only (U used to undo too).
- **Symmetrize fix:** after Mirror (which places the copy against the object's side), the model's middle was no longer at the object's centre, so Symmetrize found no matching points and seemed to do nothing, in any view. Symmetrize now moves the object's centre onto the model's middle first (the model does not move on screen), then mirrors as usual. A half model being built out from the centre is left as it is.

## v183 — Fewer false virus alarms
Some virus scanners started flagging NOVA3D.exe as a "trojan". NOVA 3D contains nothing harmful; the alarms are false positives caused by things that look like what malware does. This version removes those triggers:
- **The shortcut maker script is gone.** Create-NOVA3D-shortcuts.cmd ran PowerShell with "-ExecutionPolicy Bypass" and wrote shortcuts into the Start menu, a pattern scanners strongly associate with malware. To make an icon now: right-click NOVA3D-vNNN.exe > Pin to Start / Pin to taskbar, or Send to > Desktop (create shortcut) (README.txt explains it).
- **The exe now carries proper version details** (Properties > Details: product NOVA 3D, description, version 1.0.183.0, file name), which unlabelled programs lack.
- **No more rundll32.** The rare fallback that opens NOVA 3D in your browser (only when neither WebView2 nor Edge/Chrome is found) now asks Windows directly instead of going through rundll32, a tool malware often misuses.
- **The exe is no longer stripped** of its internal names, another thing scanners treat as suspicious. The file is slightly bigger.
If a scanner still flags it, report it to that scanner's maker as a false positive (Microsoft Defender: microsoft.com/wdsi/filesubmission, choose "Incorrectly detected as malware").

## v182 — Smart line select for points, resizable floating palettes
- **Smart point lines.** In Points mode, click a point, then double-click the point right next to it: every point along that line of the mesh is selected, in that direction. Next point up or down gives the whole vertical line; next point left or right gives the whole horizontal line. Shift+double-click adds the line to what is already selected. (Double-clicking a point without first clicking a neighbour still selects its horizontal row, as before.)
- **Floating palettes can be resized.** Every undocked palette (Move/Rotate/Scale tools, Component, a single tool, ...) has a grip on its right edge: drag it to make the palette wider or narrower, so all its buttons fit on one row. The new **↔** button in the palette's title bar puts every button on one row in one click (click again to wrap). The size is remembered.

## v181 — Smooth below 1, paint that survives undo, Clusters
- **Smooth can go below 1.** The MeshSmooth card's *divisions* now moves in steps of 0.1 from 0 to 4. A fraction rounds the last level only that far: 0.9 splits the faces and rounds them 90%, 0.5 about half way, 0 leaves the model as it was; 1.5 is one full level plus a half-rounded second one.
- **Painted faces no longer get scrambled.** Face colours (and clusters and hidden faces) now follow every change to the model: adding Smooth (or any other step), undoing it, deleting its card, switching it off, or changing its divisions. Each face keeps the colour of the face it came from.
- **New Clusters button** (Transform and scene → Component, next to Faces, and on the Coloring shelf). Select some polygons and press Clusters: they are saved as "Cluster 1", "Cluster 2", ... and listed under **Clusters** in the Explorer (below Colors) with their colour and polygon count. Click a cluster to select all its polygons again (Shift+click adds), ready to paint, hide or extrude. Double-click to rename, ✕ to delete the cluster (the polygons stay). Clusters are saved with the file and follow Smooth and other changes.

## v180 — Loop cut you can slide before letting go
- **Loop Cut** (Modeling tools shelf, or 4): press the mouse button on an edge and the loop is cut right where you pressed. Keep holding and drag along the edge to slide the loop up or down (or left and right); the model updates live and the status bar shows the position in %. Release the mouse button to keep it. Ctrl+Z undoes it, and the position can still be changed later with *pos* in the LoopCut card.
- With Symmetrize on, the mirrored loop slides with it.

## v179 — Hide hides what is highlighted
- **Hide now hides only the highlighted part** when you are in Points, Edges or Faces mode: the selected faces disappear (for points or edges, the faces they fully cover; if they cover none, the faces they touch), the rest of the object stays visible. Hidden faces can't be picked, stay in the model and are saved with the file. In Object mode Hide still hides the whole selected objects.
- **Unhide** shows every hidden face and every hidden object again. Ctrl+Z undoes either.
- On very large models (60,000+ polygons) the graphics card may still draw hidden faces.

## v178 — Hide and Unhide
- **Hide** (Transform and scene shelf, Scene group; Ctrl+H): everything selected is hidden. Hidden objects are not drawn and cannot be clicked, but stay in the scene (unticked in the Explorer) and are saved with the file.
- **Unhide** (right below it; Ctrl+Shift+H): shows every hidden object again and selects them. Both work with Ctrl+Z.

## v177 — Left shelf half as wide
- The left shelf is now half as wide (170 pixels instead of 340), giving the viewports more room. Buttons, drop-downs and sliders shrink to fit; a label too long for the width is cut short with "…" and still shows in full in its tooltip.

## v176 — Save is back in the top bar
- **Save** is back in the top bar, right before Save As (also Ctrl+S). It saves to the file you opened or last saved; for a new, unsaved scene it asks where to save, like Save As.

## v175 — Tools back on the left, every tool undockable, custom shelf
- **The open shelf's tools are back in the left column** (as a list), under the numbered shelves.
- **Every single tool button can be undocked:** drag any button (Bevel, Extrude, Mirror, ...) off the left shelf into the viewport and it becomes its own small floating palette there. Press ⇲ on the palette to put it back. Whole groups can still be undocked with ⧉ as before.
- **New custom shelf ("MY SHELF")**, a row under the numbered shelves, empty to start. Drag any tool button into it from the left shelf or from a floating palette to build your own shelf; drop onto another tool to place it before that one. Right-click a tool in it, or drag it off, to remove it. Your shelf is remembered between sessions.

## v174 — Smooth button back, works like Maya
- **Smooth** is back on the Modeling tools shelf (after Symmetrize; also Alt+S). Each click smooths the model once more, the way Maya's Smooth button does: every face is split into 4 and the shape is rounded (Catmull-Clark). A new cube smoothed twice gives the same 96-face rounded ball as Maya.
- **New cubes now start like Maya's default cube**: one face per side (res 1). Raise *res* in the Cube card for a denser box.

## v173 — Symmetrize stays on until clicked off
- **Symmetrize is now a switch.** Click it once: it copies the point moves already made from one side to the other (whichever side has them), turns on (the button stays highlighted) and switches to Points mode. From then on every point you move, and every sculpt, extrude, cut or weld, is copied to the other side automatically. Click Symmetrize again to turn it off.
- Left/right always follows the viewport you are working in: across X in the front view, across Z in a side view, and across whichever axis runs across the screen in the perspective view. Turning the view changes the mirror axis for the next edit.

## v172 — Symmetrize is back, next to Mirror
- **Symmetrize** is back on the Modeling tools shelf, right after Mirror (also Ctrl+Shift+Y). It copies your **point moves** from one side of the model to the other: left to right or right to left, whichever side has the changes. It does not copy or mirror the object itself and does not change its polygons.
- "Left" and "right" are the sides of the viewport you are working in, so it works the same in any view: in the front or back view it mirrors across X, in a side view across Z, and in the perspective view across whichever axis runs across the screen. Points on the middle line stay on it. A message says which side was copied to which and on which axis; Ctrl+Z undoes it.
- The old always-on mirroring switch (every edit repeated left/right and front/back) is still available as the command *Live symmetry (4-way)*.
- The Modeling tools row was tightened slightly so every button still fits on one row.

## v171 — Auto-rig clicks no longer change the selection
- Fixed: since v159 (where a plain click selects and replaces the selection), each click that places an Auto-rig point also deselected the model or selected whatever was under it. When the skeleton finished, the model was then not bound automatically. Auto-rig clicks now leave the selection alone, so the selected model (or every selected part) is bound as soon as the skeleton is done.

## v170 — Select panel on the right
- The Select panel (Object button) moved to the right side, at the top above the Explorer. The left column was empty after that, so it is closed and the viewports now use the full width.

## v169 — Draw merged into Modeling tools, one row
- The **Draw** shelf is merged into **Modeling tools**: World Draw, Object Draw and Free Draw now sit next to Duplicate. The numbered shelves are now 1 Primitives, 2 Transform and scene, 3 Modeling tools, 4 Coloring, 5 Render 2K, 6 Rotoscope, 7 Navigating, 8 Rigging, 9 Sculpting, 10 Experimental and proprietary.
- Every Modeling tools button fits on one row: compact buttons (no icons or undock buttons, text sized to the window), checked at 1500 and 1280 pixels wide. On a very narrow window the row scrolls sideways instead of wrapping.

## v168 — Text top bar, dark middle shelf
- The top bar next to the NOVA 3D logo is now plain text, like a menu bar: New File, Open File, Save As, file name, Export File, Create New Model, Record, Wireframe, Shaded, Wireframe + Shaded. Hovering a word highlights it; the active display mode (for example Shaded) is shown in bold, underlined teal.
- The middle shelf with the numbered shelves 1–11 now sits on a dark grey band.

## v167 — Shelf tools in a row under the numbered shelves
- When you pick a numbered shelf (1–11), its tools now appear left to right in their own row directly under the numbered shelves, across the full width of the window, instead of in a column on the left side. Long shelves wrap onto a second line. The left side keeps the Object select button.

## v166 — Modeling tools shelf trimmed
- Removed the **Symmetrize**, **Symmetrize Object**, **Smooth**, **Relax**, **Group** and **Delete** buttons from the Modeling tools shelf. The shelf now has Loop Cut, Knife Area, Add Loop Edge, Add Vertex, Group Weld, Target Weld, Extrude, Bevel, Invert, Loop, Ring, Mirror, Freeze, Merge, Duplicate and Soft Select. The commands still work from their keyboard shortcuts (Ctrl+Shift+Y Symmetrize, Alt+Y Symmetrize object, Alt+S Smooth, Shift+G Group, Delete key) and the right-click menu.

## v165 — Maya-style Smooth and Mirror
- **Smooth now works like Maya's Mesh > Smooth** (Modeling tools shelf → Smooth, or Alt+S). It is Catmull-Clark subdivision: every face is split into quads and the surface is rounded, so a box turns into a soft, pillow-like shape. The new **MeshSmooth** card has *divisions* (1–4, each one makes it rounder and 4× denser), *continuity* (1 = fully smooth, 0 = just split, shape kept) and *keepBorder* (open edges stay put, Maya's "Keep border"). The result matches Maya's numbers: a 1×1×1 box smoothed once has its corners at 0.2778, exactly as in Maya. Face colours are carried over.
- The cube's *res* can now go down to 1, like Maya's default box, for the classic smoothed-box shape.
- The old shape-keeping smoother is still there as **Relax** (Relax surface).
- **New Mirror, like Maya's Mesh > Mirror** (Modeling tools shelf → Mirror, or Ctrl+Alt+M): copies the mesh across X, Y or Z and keeps both halves in one object, with the border points merged into one piece. The **Mirror** card has *axis*, *dir* (+/-), *position* (0 = bounding box, the default: the copy sits right against the object's side; 1 = object centre; 2 = world centre), *offset*, *merge* and *threshold*. Press X, Y or Z before clicking Mirror to pick the axis. *Mirror copy (separate object)* makes a mirrored duplicate instead.

## v164 — Coloring is shelf 4, Rendering is shelf 5
- The numbered shelves are now: 1 Primitives, 2 Transform and scene, 3 Modeling tools, **4 Coloring**, **5 Render 2K**, 6 Draw, 7 Rotoscope, 8 Navigating, 9 Rigging, 10 Sculpting, 11 Experimental and proprietary.

## v163 — Numbered shelves spread across the top
- The numbered shelf buttons 1–11 now run in one row across the full width of the window, directly under the NOVA 3D bar, spread evenly from left to right instead of being clustered in the left frame. Clicking one still opens its tools in the same place in the left frame, under the Object select button. (On a narrow window the row wraps.)

## v162 — Cleaner top bar, numbered shelves under the logo
- **Top bar (next to the NOVA 3D logo):** removed *Save File*, *Save to Computer*, the export format selector (*.obj*), the *Perspective View* / *Orthographic View* buttons and the *Selected object* label. It now fits on one line: New File, Open File, Save As, file name, Export File, Create New Model, Record, Wireframe, Shaded, Wireframe + Shaded, Opacity. Ctrl+S still saves; Export File still exports (as .obj).
- **Perspective and Orthographic are clickable in the viewport.** Click the *Perspective* or *Orthographic* label in the corner of a view to show only that view; click it again to go back to the split view.
- **New shelf under the logo with the numbered buttons 1–11** (Primitives, Transform and scene, Modeling tools … Experimental). Click one and its tools show in the left shelf under the Object select button, as before. For example, 1 Primitives shows Cube, Sphere, Torus, Trapezoid, Teapot and Tree.

## v161 — Select panel trimmed to the Object button
- The Select panel above the numbered shelves now has just the **Object** button (the select tool for whole objects). The arrow, Group, Center, Point, Edge, Polygon and Sample buttons are removed. Click selects, Shift adds, Ctrl removes.

## v160 — Group weld fixed
- **Group weld (and Weld) work again while Symmetrize is on.** A mistake in the front/back mirroring added in v155 made the weld fail with an error whenever Symmetrize was on and two or more points were selected.
- With Symmetrize on, the weld is now repeated on every mirrored side (left/right and front/back), not just one.

## v159 — Select panel, and "Symmetrize" renamed
- **New Select panel at the top of the left side, above the numbered shelves.** The big arrow is the Select tool. Next to it: **Group** (click any object to select its whole group), **Center** (click an object's center dot to select it), **Object** (click an object to select it), **Point**, **Edge** and **Polygon** (select those parts of the model), and **Sample** (drag across the model and every point, edge or polygon you pass over is selected). The active choice is highlighted.
- **Click now chooses.** With the Select tool, a plain click selects what you clicked and replaces the old selection. Shift+click adds, Ctrl+click removes. (Before, every click was added to the selection.)
- **"Symmetrize 4-Way" is now just "Symmetrize"** (Modeling tools shelf, above Symmetrize Object; Ctrl+Shift+Y). One click mirrors the object left to right or right to left, whichever side has the cuts and shape changes, onto the side that is missing them, and then keeps copying every edit left/right and front/back until you click it again. If both sides already match it says so and just turns live mirroring on. The old single-plane toggle is still available as the command *Symmetrize one plane* (Ctrl+Alt+Y).

## v158 — One-click skeleton binding and weight painting
- **Binding is now one click.** In the Rigging panel (right side) the new **Skin** section has **Bind selected model to skeleton** (and **Bind all models**). If the model is part of a group the whole group is bound. If there is no skeleton yet, Bind starts **Auto-rig biped** and binds your model the moment the skeleton is finished.
- **Auto-rig now binds for you.** When the auto-rig finishes, the selected model is bound straight away. Drag joints to fit the skeleton and the automatic weights follow them; open Pose (IK) to move the character.
- **Better automatic weights.** Weights are now stored per point (up to 4 bones each) instead of being re-guessed on every frame, then eased along the surface so neighbouring points agree. Posing is faster, and a part no longer snaps between bones. Falloff and Blend in the Skin card still control the automatic result.
- **New Paint weights tool** (Rigging shelf, Skin section of the Rigging panel, or Shift+P). The model turns into a heat map of the chosen bone: blue = none, green = half, red = all. Pick the bone in the skeleton list (or Ctrl+click the model to pick the bone that owns that spot), then drag: **Add**, **Remove** or **Smooth** (Shift+drag always smooths), with Brush size and Strength sliders. Painting works across every bound part of a character at once, only touches what you can see, and can also paint the left/right mirror bone on the other side.
- **Smooth all** smooths every weight on the selected model; **Reset to automatic** throws painted weights away; **Unbind** removes the skin.
- Painted weights are part of undo/redo and are saved in the project file. Deleting a bone keeps the painted weights of the others.
- Models with 60,000+ polygons still bind (with automatic weights) but cannot be painted, because the heat map needs the normal renderer; a message says so.

## v157 — Open Maya binary (.mb) files, with Maya cameras
- **Open File, drag and drop, or dragging a .mb onto the NOVA 3D icon now opens Maya binary (.mb) files** saved by Maya 2016 or newer (tested on a Maya 2026 file with 758,547 triangles: it opens in about one second).
- **Meshes:** every polygon mesh is imported as its own object, named after its Maya transform, with the full parent/child transform chain (position, rotation in any rotate order, scale, pivots) applied. Polygons of any size are kept.
- **Cameras:** every perspective camera becomes one of NOVA's own cameras (Explorer, *Cameras*), with its position, aim at Maya's center of interest and focal length (adjusted for the film aperture when the file sets one). Pick it in the Explorer and press **Look through**. Orthographic cameras (Maya's default top, front and side) are skipped. NOVA cameras do not roll, so any roll on a Maya camera is dropped.
- **Axis convention:** Maya is right-handed and NOVA is left-handed, so Z is flipped (and the polygon order reversed) so the scene and every camera view look the same as in Maya.
- Not imported yet: NURBS and subdivision surfaces, materials and textures, UVs, normals, skeletons and animation curves, and 32-bit .mb files from Maya 2015 and older. ASCII .ma files are not supported yet.

## v156 — Transform gizmo always shows all three axes
- **Move, Scale and Rotate** now always show X, Y and Z. Each axis is labelled with its letter (red X, green Y, blue Z). When an axis points straight at the camera (for example Z in the Front view, which used to disappear), it is drawn as a short diagonal arrow instead, and you can still grab and drag it to move or scale along that axis.
- **Rotate** also draws a thin line for each axis next to its ring.

## v155 — Symmetrize 4-Way button
- New **Symmetrize 4-Way** button in Modeling tools, directly above **Symmetrize Object** (also in the right-click command list, `Ctrl+Alt+Y`). It is a switch: while it is on, every edit you make is copied in both directions across the left/right plane and the front/back plane at once, so a change on any side appears on the other three (left to right, right to left, front to back, back to front). It does not alter the model when you click it; click it again to turn it off.
- Covered edits: moving, rotating and scaling points, edges and faces; the sculpt brushes (including Grab); loop cut; extrude, bevel and other face operations; delete points, edges and faces; face painting. Knife, Add Vertex, Add Loop Edge and Weld still mirror across the left/right plane only.
- The existing **Symmetrize** button (#7) is unchanged.

## v154 — Box select picks everything in the rectangle; Save As after recording
- **Box select / highlight fixed.** Dragging a selection rectangle in Points, Edges or Faces mode now selects *everything* inside it, including the back half of an object, instead of only the front. Turn on **Affect Front Vertices** if you want the old front-only behaviour.
- **Recording finished dialog.** When you stop a recording (or **Record Animation** ends) a window opens with a preview of the video, an editable file name and three choices: **Save As…** (choose the folder and name), **Save to Downloads**, or **Discard**.

## v153 — Modeling tools tab reordered
- The first seven buttons of **Modeling tools** are now, in order: **Loop Cut, Knife Area, Add Loop Edge, Add Vertex, Group Weld, Target Weld, Symmetrize**. The *Cut* (cut selected edges) and *Knife* buttons were removed from the tab (their commands are still in the right-click command list). Everything after them is unchanged: Extrude, Bevel, Invert, Loop, Ring, Symmetrize Object, Smooth, Freeze, Merge, then Duplicate, Group, Delete and Soft Select.

## v152 — Record MP4 video; W / E / R keys fixed
- **Record** (button in the top bar next to Perspective / Orthographic View, or Alt+R): click it, work or animate, click **Stop** and an `.mp4` is saved to your computer. It records only the 3D view, copied straight from the viewport, so there is no mouse cursor, no panels, menus, timeline or messages in the video. In split view both views are recorded side by side. The skeleton dots and the move/rotate/scale handles are hidden while recording so the picture is clean. A red "Stop 0:12" shows the length while it runs. If the timeline has audio loaded, the sound is recorded too.
- **Record Animation** (Rigging → Animate): plays your timeline once from frame 0 and records it, then stops and saves by itself at the last frame.
- **Tool keys**: W = Move, E = Scale, R = Rotate, Q = Select. The buttons, tooltips and key list all show these. (Before, E did nothing, R scaled and rotate was on H.)

## v151 — Double-click row select works on hand-shaped models again
- **Double-click a face (or point) selects its whole row** by following the mesh itself: the face ring or edge loop that runs most nearly sideways through the one you clicked. Before, a row was "everything at the same height", which only worked on perfectly regular shapes: once you had moved points around, double-click picked a single face. It now works on shaped models, on rotated objects and in either viewport. Shift+double-click still adds to the selection. Triangle areas, poles and other places where a row cannot be followed fall back to the old same-height rule.

## v150 — Mouth rig and phonemes; Windows download is now the native app only
- **Windows download**: the browser-window version (the Edge/Chrome launcher) has been removed. The zip now contains just the native Windows app, `NOVA3D-v150.exe` (own window and taskbar icon), plus the shortcut maker and icon. Its README, the GitHub release, the README and the download page were updated to match.
- **Set up mouth** (Rigging tab → Mouth and phonemes): click the mouth corner, the opposite corner, the middle of the upper lip, the middle of the lower lip and (optionally) the tongue tip, and NOVA adds mouth-corner, upper-lip, lower-lip and tongue joints under the Head and Jaw. Works on cartoon, realistic, creature and robot faces. Left and right joints mirror when you drag them.
- **Mouth shapes**: one-click phoneme poses — A / I, E, O, U, M B P, F V, L / TH, W / Q, C D G K S, plus Smile, Frown and Wide open — and seven sliders (jaw open, corners narrow ↔ wide, frown ↔ smile, pucker, upper lip, lower lip, tongue). The sliders always show the real values, so they follow keys and presets.
- **Mouth keys are separate from body keys**: with Auto-key on, mouth changes key only the face joints and body changes key only the body, so you can animate speech and movement independently on the same timeline. *Key mouth now* and *Clear mouth keys* are in the card. Keys are now blended per joint, so partial keys work everywhere.
- **Lip-sync from text**: type a line, set the speed, and *Add lip-sync at current frame* turns the letters into mouth shapes (vowels, closed-lip sounds, teeth/lip sounds, tongue sounds, pauses at commas and full stops) keyed on the timeline.
- **Audio**: *Load audio* (wav, mp3, ogg, m4a) plays the voice in sync with the timeline (Play, scrubbing and loop), draws its waveform behind the timeline, and *Key jaw from audio* animates the jaw from the loudness. Audio is not stored inside the saved file.
- Joints can now have a position offset, not just a rotation (used by the lips, mouth corners and hips); it is saved, mirrored and undone like everything else.

## v149 — Pose with IK and animate on a timeline
- **Pose (IK) mode** (Rigging tab → Mode; turns on automatically when you bind skin): drag a hand or a foot and the whole arm or leg follows, bending the elbow or knee the natural way and staying inside the joint limits. Hand and foot joints get an orange ring. Dragging is two-bone IK, so it works on realistic, cartoon, creature and robot rigs alike.
- **Move the whole body**: drag the Hips joint (or use the Move X / Y / Z sliders on Hips). *Keep feet planted when moving the hips* is on by default, so the legs bend to keep the feet on the ground.
- **Timeline** (bar at the bottom of the viewport whenever a skeleton exists; also Rigging → Animate → Timeline): scrub slider with a diamond for every key, Frame / Length / FPS, Play, step ±1 frame, jump to previous / next key, Set key / Update key / Delete key, Loop, and **Auto-key** (on by default: any pose change at the current frame sets a key). Between keys the pose blends with Smooth, Linear or Hold (step) timing. Keys store every joint's pose plus the hips' position.
- **Make cycle**: pose the character, press *Make cycle*, and NOVA puts that pose at frame 0, its left/right mirror at the halfway frame and the pose again at the end. Press Play for an instant walk, run or idle loop to refine.
- Animation is saved with the file and is part of undo. Alt+K sets a key, Alt+L plays / stops. New joint dots, rings and commands in the Rigging shelf (Pose (IK), Timeline, Set key, Play, Make Cycle).

## v148 — Biped Auto-Rig: an easy animation skeleton for any two-legged character (new "Rigging" tab)
- **Auto-rig biped**: Rigging tab → *Auto-rig biped*. Pick how many fingers (0–4 + thumb) and bones per finger (2 or 3), then click 10 landmarks on your model: top of head, chin, shoulder, elbow, wrist, tip of the middle finger, hip, knee, ankle and the floor under the toes. NOVA builds a full 55-joint skeleton (hips, spine, neck, head, jaw, eyes, clavicles, arms, legs, feet, toes and every finger) sized to your character. Works on cartoon, realistic, upright-creature (turtle) and robot / armour models because you place the landmarks yourself. Right-click or Backspace undoes a landmark, Esc cancels.
- **Mirrored fitting**: drag any joint to adjust it; the opposite side follows (turn "mirror" off to move one side only). Shift-drag moves just that joint. Left side is blue, right is red, centre is yellow.
- **Rigging panel**: body-part chips (Body / Head / Jaw / arms / hands / legs) filter the skeleton tree; finger joints are hidden unless you are working on a hand. Joint sliders are named Twist / Side / Bend and every joint has sensible limits, so elbows and knees bend only the right way.
- **Hands card**: Both / Left / Right, a curl slider for each finger, All fingers, Spread, and one-click poses (Open, Relax, Fist, Point, Peace, Thumbs up, Pinch). Fingers curl toward the palm automatically. *Copy pose L→R / R→L* and *Mirror pose* shortcuts are in the shelf and command list.
- **Skinning**: *Bind skin* now binds every selected object at once, and on a biped rig each vertex is only influenced by bones within two joints of its nearest bone, so a hand no longer drags the chest.
- The rig is saved with the file (joints, mirror side and settings). New Rigging shelf (Skeleton / Skin / Pose groups). Joint tool, Delete joint, Clear Rig moved there from Navigating.

## v147 — Add Vertex (under Knife)
- **Add Vertex** (Modeling tools, right under Knife Area; also in the right-click command list): click the button, then click anywhere on an edge and a point is added exactly where you clicked, attached to that edge, so the shape does not change. A yellow dot shows where it will go as you move over an edge. Every polygon that touches the edge gets the new point as an extra corner, and the point can be selected and moved like any other. It follows Symmetrize / Mirror Polygons (the mirrored edge gets its point too) and Ctrl+Z removes it. Clicks very close to a corner are ignored so you don't create a doubled point.

## v146 — Affect Front Vertices hides the back half correctly on every shape
- **Affect Front Vertices** decides which polygons face away from the camera by looking at how the shape is really oriented, not at the way each polygon happened to be wound. Shapes built from separate pieces (the sides of a cube, the trapezoid) used to hide the wrong polygons or leave the side polygons showing; now only polygons that truly face the camera stay (a cube seen straight on shows just its front side, a sphere shows exactly its front half), and the points and edges behind them are hidden and cannot be picked. Polygons seen exactly edge-on count as facing away.
- Very large models (60,000+ polygons, drawn by the graphics card) now hide their back-facing polygons too.

## v145 — Double-click row select no longer grabs the neighbouring row
- Double-clicking a point (or face) to select everything in its row could also pick up the row beneath it on denser models, because the match distance was a fixed 1% of the model height. It now adapts to the real spacing between rows, so only the row you clicked is selected (Shift+double-click still adds to the selection).

## v144 — Smooth keeps the shape; every edge can be deleted
- **Smooth now keeps your object's shape.** It no longer rounds a cube into a sphere. It only evens out the surface: stray points and bumps on flat or curved areas are pulled back in line, sharp edges and corners (and open borders) stay put, and the size doesn't shrink. The Smooth card has *amount* and *sharp* (the angle above which an edge counts as a crease; raise it to smooth harder edges too).
- **Edges that wouldn't delete now delete.** Edges on the seams between the sides of a cube (sides built separately, wound the other way) were refused, and so were edges on the border of an open model. Seam edges now join the polygons beside them; a border edge removes the one polygon that holds it. Ctrl+Z brings them back.

## v143 — Renamed NOVA 3D, Smooth, Symmetrize object, and symmetry that catches every edit
- **The program is now called NOVA 3D**: new header logo, window and page titles, program icon (desktop / quick-launch icon too), exe and zip names (`NOVA3D-vNN…`), README and shortcut script (`Create-NOVA3D-shortcuts.cmd` makes a "NOVA 3D" shortcut). Your saved settings and palettes carry over.
- **Smooth** (Modeling tools): rounds the surface of a cube or sphere so it looks like a clean new sphere. The Smooth card on the right has *amount*, *levels* (optional extra subdivision for a finer skin) and *round* (pull toward the fitted ellipsoid). The size stays the same, open edges stay put, face colours are kept, and deleting the card undoes it (`Alt+S`).
- **Symmetrize Object** (right under Symmetrize, `Alt+Y`; replaces "Symmetrize object changes"): if you delete one half of a sphere or any model, this mirrors the half that remains across the plane and welds the seam. With no X/Y/Z chosen it works out the open plane by itself, so a sphere cut along Y works too. Symmetrize uses the same detection.
- **Symmetrize now repeats every edit.** Dragging points, edges or faces directly, and the sculpt brushes (Clay, Smooth, Inflate, Pinch…, Grab included), were not mirrored or were mirrored on X only; they now follow the Symmetrize plane (X, Y or Z).

## v142 — One numbered tab per sub shelf, colour tabs for every group, and Group weld
- **Numbered shelves reorganized.** Every sub shelf now has its own numbered tab at the top of the left panel, and each tab shows its number and what it is for: **1 Primitives, 2 Transform and scene, 3 Modeling tools, 4 Draw, 5 Rotoscope, 6 Coloring, 7 Render 2K, 8 Navigating, 9 Sculpting, 10 Experimental and proprietary**. Click a number to open that shelf; hover a tab for a one-line description. (The File buttons stay in the top bar.) The old 2/3/4/5 minimized buttons are gone, and the shelf that was number 5 (Experimental) is now number 10.
- **Colour tabs.** Every group has its own colour so groups are easy to tell apart: its label is a coloured tab and its buttons carry the same coloured edge. Pivot is yellow, Axis lock is red, Component green, Tools blue, Scene purple, Soft select orange, Camera blue, Cameras green, Rigging purple, and so on. The numbered tabs are coloured too, and the open one fills with its colour. Groups without a label (in Modeling tools) change colour at each gap.
- **Group weld** (Modeling tools, next to Target Weld): with points, edges or faces selected, it merges all of them into one single point at the centre of the group; faces and edges that collapse are removed. Ctrl+Z undoes it, and it works with symmetry on. Select two or more points or edges, or one or more faces.

## v141 — Click the middle of the view cube to focus on the selection; pan the orthographic view
- **Focus:** click the centre of the view cube (a ring lights up and the tip says "Focus on the selection") and the viewport centres and zooms onto what is highlighted: a face, edges, points, or the selected object(s). The direction of view does not change. Works in both the Perspective and Orthographic cubes.
- Clicking a side of the cube still turns the view to that side, and now fits the highlighted face, edges or points instead of the whole object whenever something is selected in edit mode.
- A very small selection (a single point) is only centred; the zoom is left alone.
- **Orthographic view:** Alt + left-drag and right-drag now pan the view (before they did nothing there, so in edit mode, where dragging on empty space draws a selection box, there was no way to move the view). Dragging on empty space with the left button in object mode still pans.
- Checked the Move tool with the left mouse button in all six orthographic directions (Front, Back, Right, Left, Top, Bottom), in split and single view, on the object, on selected points and on faces, with the centre handle, each axis arrow and by dragging the body: all of them moved as expected.

## v140 — Desktop, Start menu and Quick Launch icons with the lighter-clothed lady
- The exe icons already carried the lighter artwork from v138, but a shortcut or pin made from an older version keeps its older picture (each version has its own file name and Windows caches icons).
- The zip now includes **Create-Just3D-shortcuts.cmd**: double-click it and it makes a "Just3D" shortcut on your Desktop, in the Start menu and in Quick Launch, pointing at the native exe in the folder and using the new icon, then asks Windows to refresh its icon cache. Run it again after moving the folder or updating.
- The zip also includes **Just3D.ico** (the same picture) in case you want to set an icon by hand.

## v139 — Shelves 2–5 sit minimized next to the open shelf
- The shelf header (for example **1 Basic Modeling Tools**) now has the other shelves as small numbered buttons **2 3 4 5** to its right, in the same window.
- Click a number and that shelf takes the place of the open one; the shelf you were on shrinks to its number in the row. So clicking **2** replaces shelf 1 with shelf 2 and **1** becomes a small button, and so on for 3, 4 and 5. Hover a number to see the shelf's name.

## v138 — The icon lady stands out against the dark blue
- Her clothes are lighter: the dark blue armor is now light steel and the dark red cape and boots are bright red. Skin, hair, the sword's blue glow and the energy beam are unchanged.
- Updated everywhere the artwork appears: the logo in the top bar, the browser tab icon, the project page, and the icon on both Windows exes (Just3D-v138.exe and Just3D-v138-native.exe, including the taskbar icon).

## v137 — Drag an image into a viewport to use it as a rotoscope
- Drop a picture (PNG, JPG, GIF, WebP or BMP) onto the Perspective or Orthographic viewport and it becomes the rotoscope image for the side that viewport is looking at (Front/Back, Right/Left or Top/Bottom). Dropped anywhere else in the window, it goes to the Orthographic view's side. OBJ and project files still open as before.
- The rotoscope image always sits behind the model: it is drawn first with no depth, so the model is never hidden by it.
- The Perspective view now shows the rotoscope planes too (before, only the Orthographic view did), in both the GPU and the non-GPU render paths. The image is saved and loaded with the project as before.

## v136 — Scene buttons and keys: Remove object, Undo (U), Redo (Y), Save (Ctrl+S), Load (Ctrl+L)
- The Scene group in **Transform and scene** now holds: **Remove object**, **Clear**, **Undo**, **Redo**, **Save** and **Load**. (Object mode moved up next to Points, Edges and Faces.)
- **U** = Undo (Ctrl+Z still works). **Y** = Redo (Ctrl+Shift+Z and Ctrl+Y still work). **Ctrl+S** = Save. **Ctrl+L** = Load (opens a file; Ctrl+O still works). **Shift+Delete** = Remove object.
- The Y axis lock moved from **Y** to **Shift+Y**, because Y is now Redo. X and Z are unchanged.

## v135 — Sculpt, Paint and Joints on huge models; every button under about 2 seconds
Tested on a 700,000-point / 1,400,000-polygon model (the turtle) and a 1,000,000-point / 2,000,000-polygon model (freeza). Timings are from a software-rendered test machine; a real graphics card should be as fast or faster.
- **Sculpting works on huge models.** Clay, Grab, Smooth, Crease, Flatten, Inflate and Pinch (with Subtract and Symmetry) now run on the same fast big-model path as Edit mode. Each step of a stroke takes about 0.2–0.4 s on both models. The brush ring follows the mouse without redrawing the model. Build-up resolution and Add detail are skipped on huge models (they would add millions more polygons).
- **Paint tool and Joint tool work on huge models.** The paint brush covers a small disc of polygons so a stroke is visible; only the painted polygons are rewritten. Bind skin to skeleton takes about 1.2 s on the turtle.
- **Faster commands on huge models:** Weld 8 s to 2.4 s, Freeze (delete history) 2.7 s to 1.3 s, Loop cut selected edges 41 s to under 2 s (it cuts the first 2 selected edges at a time on huge models), Select edge loop 6.7 s to 0.5 s, Symmetrize 5.4 s to about 3 s, Bevel 2.5 s to 1.9 s, Paint selected faces 1.6 s to 0.5 s, Extrude 1.1–1.7 s.
- Turning the graphics card off now declines, with a message, on huge models (drawing 2 million polygons on the processor took 14 s for every change).
- **Add loop edge** is still not available on models over 60,000 polygons (it shows a message and suggests Loop cut); Add detail and build-up resolution are also off for them.
- Both the native Windows app and the original version are in the one zip and use the same program.

## v134 — Big models edit in under two seconds per step
Tested on a 700,000-point / 1,400,000-polygon model (the turtle). Timings are from a software-rendered test machine; a real graphics card should be as fast or faster.
- **Soft select** on a big model: about 0.5 s (it used to hang).
- **Extrude after moving points** on a big model no longer falls back to the slow drawing path (it took 50 s; now 1.4 s).
- Measured on the turtle: move points 0.5 s, rotate 0.5 s, scale 0.4 s, extrude 1.4 s, knife 0.35 s, Knife Area 1.6 s, Separate and Cut 1.2 s, box select 0.3 s, undo/redo about 1 s, select all / invert / clear under 1 s, save 2 s, reload 2 s.
- Sculpt, Paint, Joints and Add loop edge now say so, instead of freezing, when the model has more than 60,000 polygons. Use the Edit tools, or Separate and Cut a part and sculpt that.
- Both the native Windows app and the original version are in the one zip and use the same program.

## v133 — Affect Front Vertices moved to shelf 5; one zip with both Windows versions
- The **Affect Front Vertices** button moved from shelf 1 (File row) to shelf 5, Experimental and proprietary.
- The Windows download is now one zip, `Just3D-v133-windows.zip`, holding both the native Windows app (`Just3D-v133-native.exe`) and the original browser-window version (`Just3D-v133.exe`).

## v132 — Big models open and turn smoothly; native Windows app
- **Big files:** OBJ files with a high megabyte count now open far faster and in much less memory. The OBJ is read straight from the file in slices with a "Reading ... %" message (the window stays alive), instead of one huge text string. Examples: a 5 MB / 90,000-face model opens in 0.8 s (was 3.3 s); a 29 MB / 490,000-face model in 6 s (was 35 s); a 116 MB / 2-million-face model in 23 s (it used to hang).
- **Big models turn smoothly:** a model with 60,000 or more faces is kept on the graphics card as ready-made triangles and drawn by the card, so orbiting, panning, zooming and moving it is instant (before, every redraw took seconds). Clicking such a model selects it, and Move works on it. The picture matches the normal drawing. Editing, drawing, painting and cutting tools on a big model still work the normal (slower) way.
- The undo history now has a memory limit, so repeated edits on a big model can no longer run the browser out of memory (it keeps fewer undo steps when the model is huge).
- **Native Windows app:** new `Just3D-v132-native.exe` (in `Just3D-v132-windows-native.zip`): the same program in its own Windows window with its own taskbar icon, no browser window. It uses the Microsoft WebView2 component that ships with Windows 10/11 (falls back to an Edge/Chrome app window if it is missing). It asks Windows to use the high-performance graphics card (NVIDIA/AMD) instead of the built-in graphics, handles high-DPI screens, shows the file name in its title bar, and opens files dragged onto the window or the exe.

## v131 — Separate and Cut: the new piece is free-standing
- The piece cut off by **Separate and Cut** is now a completely independent object. Before, it joined the original's group (for example the "Model" group of an imported file), so it was listed under it and moved together with it. Now it is not in any group, so moving, rotating or deleting one never affects the other.

## v130 — Shelf 5: Experimental and proprietary, Separate and Cut
- New shelf **5 – Experimental and proprietary**, with a new **Separate and Cut** button.
- **Separate and Cut:** select an object, press the button and drag a window over the part you want (a foot on an imported human model, say). The object is cut along the four sides of your window and everything inside becomes its own object, selected and ready to edit. The original keeps the rest.
- The cut goes all the way through along the view direction, so use a view where the part is clear of the others (Front, Side...). Faces the window edge crosses are split exactly along the edge, so the two pieces fit back together with no cracks. Face colours are kept on both pieces. Cut ends are left open (no cap).
- Both pieces become plain geometry (like Freeze); the new piece keeps the original's position, rotation and scale. Undo, redo, save and load all work. Right-click or Esc leaves the tool.

## v129 — Taskbar icon
- The Windows launcher now puts the Just3D icon on the Just3D window itself, so the taskbar and Alt+Tab show the Just3D logo instead of the browser's generic globe icon. (Edge ignored the page icon for windows opened from a local file; v104's page-icon fix was not enough.)
- The launcher stays running quietly in the background while a Just3D window is open (it does this only to keep the icon applied) and exits a few seconds after the window closes.
- Programs/app: no change to the modeling program itself.

## v128 — Drag and drop to open
- Drag an **.obj** (or a Just3D .json) file onto the Just3D window and it opens immediately; a blue "Drop to open" overlay shows while the file is over the window. Other file types get a short message instead.
- Drag a file onto the **Just3D .exe icon** (or use *Open with* / pass it on the command line) and Just3D starts with that file already open, with no tip dialog in the way.
- Dropped files open exactly like File > Open, and set the file name in the title bar.

## v127 — Knife Area
- New **Knife Area** button in Modeling tools, directly under Knife. Drag a straight line across the surface, from one edge to another: only the faces that line crosses on the visible side are cut, along the line you drew. Nothing behind them is touched (the regular Knife slices the whole object).
- The ends of the line snap to a point or edge close by (like Object Draw), so a line dragged edge to edge starts and stops exactly on those edges. Shift snaps the angle. If the line passes behind a hole or another part of the object, each visible stretch is cut on its own.
- The tool stays on for the next line; right-click or Esc leaves it. Each cut is saved in the history (as an Imprint step), repeats on the mirrored side when Symmetrize is on, and comes back when a project is saved and reopened.
- Under the hood the Imprint step can now cut an open line as well as a closed outline.

## v126 — Add loop edge keeps going
- **Add loop edge** now stays active and chains: after an edge is added, its end point becomes the next start point, so every further click adds the next edge (A to B, then B to C, and so on). Click any other point that is not offered as a partner to start from there instead; click the start point again to drop it.
- **Right-click leaves the tool** at any time (Esc still cancels the current start point first, and leaves the tool on the second press).

## v125 — Add loop edge
- New **Add loop edge** button in Modeling tools, directly under Knife. Click one point, then click another point on the same face: the face is cut in two by a new edge between them. Keep clicking to add more edges.
- The yellow dot marks the first point and white dots show which points can be joined to it (the other corners of the faces it touches). A yellow line previews the edge. Points that are already joined by an edge, or are not on a shared face, are not offered. Esc or right-click cancels the first point; Esc again leaves the tool.
- The new edge is a normal edge: select it in Edges mode, loop cut, extrude or bevel the faces on either side, and so on. It is saved in the history (as a **Connect** step), repeats on the mirrored side when Symmetrize is on, and comes back when a project is saved and reopened.

## v124 — Top bar wraps so Wireframe + Shaded is always visible
- The top bar was wider than most windows and quietly clipped everything past the right edge, which hid **Wireframe + Shaded** (next to Shaded), Opacity and Affect Front Vertices. The bar now wraps onto a second row instead, and the Selected object group (Wireframe, Shaded, Wireframe + Shaded, Opacity) always moves as one block.

## v123 — Free Draw
- New **Free Draw** button in the Draw row, under Object Draw. It works exactly like Object Draw (drag for a freehand curve on the surface, click for corners, right-click or Enter to cut the outline into the mesh as real edges, faces inside selected so Extrude works straight away), but nothing snaps: every point lands exactly where you put the cursor on the object, not on a nearby vertex or edge.
- An outline drawn wholly inside one face now works too (it used to say nothing was cut). The face becomes an inner face plus a ring, joined to two corners of the face by two extra edges so the mesh stays closed. The inner face is selected, so it can be extruded at once.

## v122 — Object Draw always draws on the side facing you
- Fix: in the Orthographic view, Object Draw picked the far side of the object (the back of a sphere seen from the front). It now always lands on the surface that faces the camera, in the Orthographic and Perspective views.

## v121 — Object Draw, Duplicate and Group icons
- New **Object Draw** button in the Draw row, under World Draw. It works like World Draw, but instead of drawing on a flat plane it follows the surface of the object under the cursor: **drag** for a freehand curve, **click** for corners, and the line bends around the object. Start or end on a vertex or an edge and it snaps there (a yellow ring shows the snap).
- **Right-click** (or Enter) closes the outline and cuts it into the mesh as real edges and points, joined to the existing geometry. The mesh stays watertight, the surface shape does not change, and the new lines are flat like all the others: edit them in Points / Edges mode, move, bevel, loop cut, and so on.
- The faces inside the new outline are selected in Faces mode, so **Extrude** works right away. Backspace removes the last stroke and Esc cancels.
- The cut is saved in the history as an **Imprint** step and comes back when a project is saved and reopened.
- The **Duplicate** button now has an icon of three separate, unjoined spheres. The old joined three-sphere icon moved to **Group**.

## v120 — World Draw (new Draw shelf)
- New dark blue **Draw** row under Modeling tools, with one button: **World Draw** (also the N key).
- Draw an outline straight into the scene: **drag** to draw a freehand curve (an arch, the profile of a sphere) and **click** to add straight corners. Strokes can be mixed and continued as often as you like.
- **Right-click** (or press Enter) closes the outline: the end joins the start and the shape becomes one solid, flat polygon face. It is selected in Faces mode, so Extrude works straight away, and every point can be edited (Points mode, move, bevel, loop cut and so on).
- Drawing happens on the world plane (XY, XZ or YZ) that faces the camera most squarely, so the Front, Right and Top views draw flat on the matching plane. The plane is shown as a faint grid, and the outline is previewed in both views while you draw.
- Freehand strokes are smoothed and thinned automatically, so a circle becomes a few dozen points rather than hundreds. Backspace (or Ctrl+Z) removes the last stroke, Esc cancels the outline.
- The new face faces the camera that drew it, so Extrude pushes toward you.
- Fix: polygons with a concave outline (a drawn arch, for example) now fill correctly on screen, in the ray trace and in STL export; before, only convex polygons were cut into triangles properly.

## v119 — View cube arrows
- The arrows around the orthographic view cube now turn to the side that is on that side of the cube: from Front, left goes to Left and right goes to Right; from Back, left goes to Right and right goes to Left (the face drawn on that side); then round the four sides. Up is Top, down is Bottom.

## v118 — Soft Select (Maya style)
- New **Soft Select** button in Modeling tools (also Alt+B). While it is on, moving, rotating or scaling selected points, edges or faces also pulls the points around them, strongest next to the selection and fading to nothing at the falloff radius. It stays on until you click it off.
- **Falloff radius** slider, **Volume / Surface** distance (Surface follows the edges of the mesh, so a fold or gap does not carry the pull across), and a falloff curve (Smooth, Linear, Sharp, Round).
- The pulled points and faces are shown with a heat colour from yellow (full pull) to red (almost none).
- Works together with Mirror/Symmetry editing and with Undo.

## v117 — Undo and Redo keep your selection
- After undoing (or redoing) a move, extrude or any other edit, the selected points, edges, faces and objects stay selected.

## v116 — Rename in the Explorer, rotoscope saved with the project, View cube fits the object
- Double-click an object, a model/group or a colour in the Explorer to type a name for it. Enter or clicking away keeps it, Esc cancels. Colour names are saved with the project.
- Rotoscope images (and their position, size and opacity) are now stored inside the saved project .obj, so they come back when you open it.
- Clicking a face of the view cube (or its arrows) now also centres on the selected object and zooms to fit it, in both views.
- Zoom limits widened so small objects can be framed closely.

## v115 — Select can be switched off; Grid icon
- The **Select** button (and the Q key) is now a switch: click it again to turn it off and go back to the transform tool you used last (Move, Rotate or Scale). Before, it could only be turned on.
- The **Grid** button now has a tic-tac-toe style empty-field icon.

## v114 — Vertex delete like Maya; Select keeps transforms; World button
- **Delete on points** now follows Maya's Delete Vertex: a point is only deleted when it sits on a single line (exactly two edges pass through it). Its two edges become one and every polygon keeps its shape. Points where three or more edges meet are structure and are left alone (a message says so). To remove such a point, delete its edges first, then delete the point. This is the clean-up for the points left over after edges are deleted. (v113 joined all polygons around the point instead.)
- **Select** no longer locks you out of editing: it keeps the transform tool you used last (Move to start with), so the gizmo and dragging still move, rotate or scale the object, points, edges and faces while Select adds to the selection. Pick Rotate or Scale, then Select, and that gizmo stays.
- **World** button in Axis lock: clears any X/Y/Z lock so moving is free in every direction. It lights up when no axis is locked.

## v113 — Delete removes only what is selected; Save File saves in place; axis icons; Select tool picking
- **Delete** (button, Delete key or Backspace) now works in every mode and removes only what is selected: in Objects mode every selected object; in Faces mode just those polygons; in Edges mode just those edge lines (the two polygons beside each edge become one); in Points mode just those points (the polygons around each become one). Nothing else is touched, vertex numbers stay the same, and with Symmetrize on the mirrored partners go too. Before, the button only worked on one object and only outside edit mode.
- **Save File** writes the whole project (every object, tree, sphere, group, colour and edit history) into the current file with no pop-up. **Save As** names the file; the name shows in the top bar (with a dot when there are changes since the last save) and in the window title. **Open File** loads a project and remembers its name. In a browser that allows it (Edge or Chrome on Windows) saving writes straight into the chosen file; otherwise the file is downloaded again under the same name. Ctrl+S saves, Ctrl+Shift+S is Save As, Ctrl+O opens a file (the text box is now Ctrl+Shift+O).
- **Axis lock icons:** X is a red up arrow, Y a yellow left-right arrow, Z a blue tapered arrow pointing back and forward.
- **Select tool picking:** with Select on, clicks add to the selection; with Select turned off (Move, Rotate or Scale), picking a new point, edge, face or object replaces the selection so nothing else stays selected. Shift always adds. Dragging a box works in every tool, and every visible item inside the box is selected (checked on a sphere in all three modes).

## v112 — Symmetrize works on every point; Affect Front Vertices hides back polygons
- **Symmetrize** (and live mirroring) was tested on every point of a sphere, torus, cube, trapezoid and teapot, with move, rotate and scale. Fixes: points on the mirror plane now stay on it, so they can no longer be dragged off and break the symmetry; a selection that holds points from both sides now mirrors from the side it mostly lies on (before, those points were just moved the same way and the result was lopsided); and finding a point's mirror partner no longer fails when a coordinate sits on a rounding boundary. Selecting every point and moving it still moves the whole model.
- **Affect Front Vertices** now also hides the polygons that face away from the camera on the object being edited, so the back of the model is out of the way while you work.

## v111 — Symmetrize is a switch
- **Symmetrize** now stays on once clicked (the button lights up). Clicking it mirrors the modelled side across the plane right away, and from then on every edit you make (move, rotate, scale, loop cut, knife, extrude, bevel, weld, delete) is repeated on the opposite side, until you click Symmetrize again to turn it off. Press X, Y or Z first to choose the plane. This replaces the removed Mirror Polygons button (Alt+X still toggles the same live mirroring).

## v110 — Mirror Polygons button removed
- The Mirror Polygons button is gone from Modeling tools. The Alt+X shortcut and the right-click menu entry still toggle it; Symmetrize is unchanged.

## v109 — Polygon modeling subshelf removed
- The now-empty Polygon modeling subshelf (just a second Move / Rotate / Scale) is gone from Basic Modeling Tools. The Move, Rotate and Scale buttons in Transform and scene are unchanged.

## v108 — Shelf: component and pivot buttons moved
- Points, Edges and Faces now sit in Transform and scene, beneath Grid. Center Pivot and Center to Object follow them. The Polygon modeling row keeps its Move, Rotate and Scale buttons.

## v107 — Symmetrize copies cuts, not just point edits
- **Symmetrize** and **Symmetrize Object Changes** now work out which side of the plane you modelled by comparing every point with its mirror image. Loop cuts, knife cuts, extrusions and other shape changes on one side are kept and copied to the other side, whichever side you worked on. Before, Symmetrize always kept the positive side, so changes made on the negative (left) side were thrown away, and the "changes" version only looked at moved points. If there are no cuts, it uses the side with the larger point edits, and with no differences it keeps the positive side. A toast tells you which side was kept.

## v106 — Mirror Geometry removed
- The Mirror Geometry button is gone from Modeling tools, and its right-click menu entry and Shift+Y shortcut are removed, along with the separate-copy mirror command. Mirror Polygons (Alt+X) and Symmetrize are unchanged. Scenes that already contain a Mirror operator still load.

## v105 — Loop cut follows the shape; Mirror Polygons covers the modeling tools
- Loop cut (and Cut selected edges) now places the new points on the object's own curve, so a loop cut on a sphere stays round and on a torus stays on the tube, and a cube keeps its flat faces and sharp edges. No fixing-up of the new points is needed. (Sharp corners over 55 degrees and points with no straight continuation, such as poles, use a straight line.)
- With **Mirror Polygons** on (Alt+X, plane chosen with X / Y / Z), these tools now also act on the opposite side: Loop cut, Cut selected edges, Extrude, Bevel (faces), Weld, Target Weld, Knife and Delete faces, in addition to moving, rotating and scaling points. A loop that already crosses the mirror plane is cut once. Edge Bevel is not mirrored yet.

## v104 — Free-move handle and window icon
- The Move gizmo now has a yellow square at its centre. Drag the arrows to move along one axis, or drag the square to move freely in the plane of the screen (hold Shift to move toward or away from the camera). Works for points, edges, faces and whole objects. Before, clicking the centre grabbed the red X arrow, so you could only move along one direction.
- The Just3D logo is now the page icon, so the running window shows it in the taskbar / quick launch instead of the browser's icon.

## v103 — Wireframe stays a wireframe in Points / Edges / Faces mode
- An object set to Wireframe no longer turns solid black when you enter Points, Edges or Faces mode (for example to move points with a rotoscope image behind it). It now stays see-through, so the rotoscope image and the wires remain visible. Selected faces are tinted. The global Wire view mode behaves the same way.

## v102 — Affect Front Vertices
- New **Affect Front Vertices** button in the top bar (next to Opacity). While it is on, selecting points or faces only picks what faces the camera: box selection, Select all (Ctrl+A) and Invert selection skip anything hidden behind the model. Pressing it also removes already-selected hidden points, faces or edges from the selection. Press it again to select through the model as before.

## v101 — Shelf rearranged
- Viewport settings (Wireframe, Shaded, Opacity) moved from the left shelf to the top bar, next to Orthographic View. The Viewport settings subshelf is gone.
- Target Weld, Duplicate, Group and Delete moved into Modeling tools. The plain Weld button is removed from the shelf (the Weld command is still on the right-click menu).

## v100 — Unlimited orbit, right-drag direction fixed
- Orbiting the perspective view is no longer limited to about 160 degrees up and down: you can go over the top and keep turning (right-drag, left-drag orbit and the view cube).
- Right-drag left/right now matches up/down: the surface nearest you follows the mouse (drag right and it moves right, drag down and it moves down), including when the view is upside down.

## v99 — Viewport settings
- New **Viewport settings** subshelf under Transform and scene, with **Wireframe**, **Shaded** and an **Opacity** slider. They change only the selected object (or every object in the selection), so one object can be a wireframe or see-through while the rest stay solid.
- Wireframe toggles back to shaded when pressed again. Opacity 100 is solid. Settings are saved with undo/redo and scene files. They affect the viewport only (not 2K renders).

## v98 — Duplicate and Target Weld icons
- Duplicate shows a cluster of spheres; Target Weld shows a bullseye.

## v97 — Knife, Mirror Geometry and Freeze icons
- Knife shows a blade cutting a line, Mirror Geometry shows two spheres either side of a mirror line, and Freeze shows snowflakes (on both the Modeling tools and Sculpting shelves).

## v96 — Tool icons
- Move, Rotate and Scale buttons show the standard four-arrow, circular-arrow and diagonal-arrow icons (Transform and scene, and Polygon modeling).
- Points shows stars, Edges shows a couple of wavy lines, and Faces shows one long flat rectangle.

## v95 — One button per line, collapsible headings, primitive icons
- Every button in Basic Modeling Tools is on its own line.
- The dark blue headings (Primitives, Transform and scene, Polygon modeling, Modeling tools, Rotoscope, and the headings on the other shelves) can be minimized and expanded with a click, like the numbered tabs. A small arrow shows the state and your choice is remembered.
- The primitive buttons show a picture: cube, sphere, torus, trapezoid, teapot and tree.

## v94 — Right-drag up/down reversed
- Dragging with the right mouse button now tilts the perspective view the opposite way vertically (drag down lowers the view, drag up raises it). Left/right and Alt-drag are unchanged.

## v93 — Rotoscope
- New **Rotoscope** subshelf under Modeling tools. **Load image…** opens your computer's own file dialog (This PC, every drive and folder) and the picture appears in the orthographic window, behind the model.
- **Move / Scale**: drag the image to move it, drag a yellow corner to scale it. Sliders for Opacity, Size, Left / right and Up / down; **Visible** and **Remove** buttons.
- The image is fixed in the model's world, so zooming and panning scale and move it with the object. One image per plane (Front / Back, Right / Left, Top / Bottom); the Back, Left and Bottom views show the same image as seen from behind. The perspective view does not show it.
- Rotoscope images are not saved in scene files yet.

## v92 — View buttons; orthographic view stays flat
- Two new buttons beside **Create New Model**: **Perspective View** and **Orthographic View**. Each shows that view full size; click the active one again (or press `Space`) to return to split view.
- The orthographic view can no longer be rotated into 3D. It only sits on the six straight-on views (Front, Back, Right, Left, Top, Bottom), chosen with the view-cube arrows or cube faces; Alt-drag, right-drag and dragging the cube no longer orbit it. The perspective view is unchanged.

## v91 — Center to Object moved; desktop icon
- **Center to Object** moved from Primitives to Polygon modeling, right after Center Pivot.
- `Just3D.exe` now carries its own desktop icon (Just3D logo with the warrior artwork, 16–256 px).

## v90 — History panel shows the current change only
- The History panel (the non-destructive operator stack) shows only the current change as an open card.
- Earlier changes are listed beneath as **Past changes (n)**, most recent first; click one to open it. A disabled step shows `(off)`. Open/closed state is remembered while you work.
- Panel heading renamed from "Operator stack" to "History".

## v89 — Sculpting headings
- Brushes, Radius, Intensity, Falloff and Resolution are dark blue full-width headings with white text, each with its controls underneath.

## v88 — Navigating headings
- Camera, Cameras and Rigging are dark blue full-width headings with the buttons beneath.
- Removed the dead "Ortho" button (the projection switch no longer exists).

## v87 — Dark blue section headings
- Primitives, Transform and scene, Polygon modeling and Modeling tools (and the headings on the other tabs) are dark blue bars with white text.

## v86 — Accordion shelves in the left column
- Each numbered tab opens its shelf directly underneath it; opening another tab closes the first.
- Left column widened; buttons wrap onto more lines.

## v85 — Logo to the top, Explorer + History on the right
- Logo moved back to the top strip, left of the File buttons.
- Explorer moved to the right-hand panel with History underneath it.

## v84 — Numbered tabs moved to the left column
- The four tabs became a vertical list at the top of the left column.

## v83 — Merge
- New **Merge** button (`Alt+J`): select two or more objects (Shift+click) and join them into one.
- Faces of each object that lie inside the other are deleted and the nearest seam points are welded. Two overlapping spheres joined with no open edges in testing. Face colours are kept.
- Limitations: the seam is face-level (can look jagged), the sources' own history is baked in, and `Ctrl+Z` undoes the merge.

## v82 — Extrude always goes outward
- Extrude (and Bevel depth) always push away from the object regardless of face winding: inside-out meshes, a single flipped face and meshes with holes all extrude outward.

## v81 — File row beside tab 4
- The File row (New File, Save File, Export File, format, Save to Computer, Create New Model) moved into the top strip and is visible on every shelf.

## v80 — Beam behind the logo
- The blast from the logo artwork stretches behind the whole "Just3D" word; the text stays readable.

## v79 — Logo artwork
- Miniature logo artwork with a transparent background added beside the wordmark.

## v78 — Top button bar removed
- The 26 buttons beside the logo and their bar were removed from view (still wired up internally).

## v77 — Named shelf tabs
- Tabs read: 1 Basic Modeling Tools, 2 Coloring and Rendering, 3 Navigating, 4 Sculpting.

## v76 — Symmetrize Object Changes moved
- Button moved to Modeling tools, right after Symmetrize.

## v75 — Symmetrize carries paint and deletes
- Symmetrize and Symmetrize Object Changes clone painted face colours to the mirrored side; deleted faces appear as holes on both sides.

## v74 — Symmetrize Object Changes (`Alt+Y`)
- Finds the side of an object where point edits were made and clones it to the other side using a Symmetrize step added to the end of the history. Nothing earlier is lost.

## v73 — Renamed to Just3D
- Renamed from "Simply 3D" (page title, logo, welcome popup, OBJ export header).

## v72 — Starts orthographic + shortcut popup
- Opens in orthographic-only view with a keyboard-shortcut popup (`Shift+?` reopens it; "Don't show at startup" option).
- Reset camera also resets the orthographic view.
- First packaged as a Windows launcher.

## v71 — Space toggles split view
- `Space` switches between split view and perspective-only.

## v70 — Orthographic view arrows
- Arrow buttons around the orthographic view cube: left/right step Front → Back → Right → Left, up = Top, down = Bottom.

## v69 — Two viewports
- Left viewport is perspective only; right viewport is orthographic only. Each has its own camera and view cube.

## v68
- Loop cut after scaling an object keeps the existing geometry in place and adds the loop to it.

## v1 – v67 — Early versions (grouped)
Started as an XSI-style modeler prototype, then grew to include:
- Clicking empty space deselects points but keeps the object active; Shift keeps the selection.
- Keyboard shortcuts: `U`, `P`, `E`, `F`, `S`, `Alt+P`, `H`, `Home`.
- Create New Model: renameable model tabs with on/off checkboxes and hidden objects.
- New File, and starting with a single sphere.
- Double-click selects a row of points/faces at the same height; Shift adds to selection, Ctrl removes.
- Box select also picks points on the back side.
- Delete faces; Weld and Target Weld.
- Mirror Geometry (reflected copy across a plane) and Mirror Polygons (symmetry editing: moves, deletes and paint repeat on the opposite side).
- Undockable floating palettes for every shelf group.
- Highlight to Render (render a close-up of a selected area).
- Knife and loop cuts preserve painted colours.
