# Design system — 0.11

One token system across Command, Orbit, Midnight and Studio. Command tokens: background #07121b, surface #0e202c, text #e7f1f5, secondary #a5bbc8, line #294451, accent #91e3e6, amber #e8bb80. Existing themes preserved.

Typography: local OFL Vazirmatn variable font, default 16px for new preferences; 14/15/16/18px selectable. Body 400–500, key headings 550–650. Noto formal, Lalezar display/Vazirmatn body and Inter/Vazirmatn remain selectable. User's existing text size retained. Persian labels and mixed-direction IDs use directional isolation.

Composition: central next action/time field; peripheral project/today rails; open task queue below. Mission places the timer between task context and sound controls. Layout collapses below 1190/900/760px. At laptop heights the core shrinks so the primary action remains visible. Panels use restrained angular/asymmetric corners and thin technical rules, not repeated dashboard cards.

SVG rings and wire geometry are original. The progress arc shows remaining session time; decorative ticks have aria-hidden and are not fake metrics. Screen data always derives from current workspace records.

Motion: 450ms entrance; one 45s orbital transform only during running sessions in cinematic mode. Subtle disables orbit animation; Off removes decorative sphere, glow and grid; reduced motion and hidden tabs disable transitions/animations. No audio autoplay.

References: Cantina Creative Iron Man 3 (https://www.cantinacreative.com/film/iron-man-3), John Likens process (https://www.johnlikens.com/project/ironman-3/), GMUNK Oblivion (https://gmunk.com/OBLIVION-GFX/Collect). Adopted: layered focal hierarchy, consistent frame grammar, purposeful peripheral information. No film images, logos, audio or copied code in the app.

Qualitative feedback: Rainmeter clutter discussion (https://www.reddit.com/r/Rainmeter/comments/d45h1r); Spirit City positive/negative reviews (https://steamcommunity.com/app/2113850/reviews/?browsefilter=toprated and /negativereviews/?browsefilter=toprated). Informed intensity controls and preserving real task utility; not statistical validation of this design. Arwes was a reference only, not added as an unmaintained dependency.
