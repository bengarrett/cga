# CGA

[![Go Reference](https://pkg.go.dev/badge/github.com/bengarrett/cga.svg)](https://pkg.go.dev/github.com/bengarrett/cga)

CGA decodes the 4-color IBM CGA static graphics screens often found in the PC games of the 1980s, and exports them to images.

#### Features

- Pure Go with no external binary dependencies.
- A purposeful command line tool that exports to compact PNG images and also BMP.
- Scale option, that is on by default to increase the original 320x200 pixel screens.
- Export using one of six CGA palettes.
- Support for the Go `image.Image` value to export to any other format you wish.

#### CGA screens?

Personal Computer systems of the 1980s were exceedingly slow and typically utilitarian.

Other microcomputer platforms and gaming consoles of that era were designed with software and hardware optimizations for game performance and aesthetics. But the IBM PC ecosystem focused on business, where storage capacity, font and text resolution took precedence over audio and color fidelity or usability.

Game software of the time often targeted children, and publishers on the IBM PC frequently sold games on easy to use floppy disks. These disks were physical media that could be inserted into the PC and would launch themselves like video game console cartridges.

However, unlike console cartridges that were made of chips and circuit boards, floppy disks were a far slower medium. This led developers to frequently insert these static title screens or logos that could be copied directly into the computer's video memory for a near-immediate display. And instead of a blank load screen, it gave the gamer visual feedback and confirmation that the slow-loading software was actually working.

Game crackers on the PC eventually reversed this system and for the few years of 1986-89, they would replace these game title screens with their own cracker credit screens, created in tools such as [PC Paint](https://winworldpc.com/product/pc-paint/100a). And likely copied the idea from kids who did the [same thing](http://artscene.textfiles.com/intros/APPLEII/.thumbs.html) on the Apple II a couple of years earlier.

#### Supported screens

- Interleaved Raw Video RAM CGA memory dumps.
- Linear Video RAM CGA memory dumps.
- BSAVE binary memory-dump format used in the PC programming languages IBM BASIC, GW-BASIC, and QBASIC.
- MS-DOS and PC-DOS, .COM (dot com) self-displaying programs with an embedded 16 KB CGA screen.
- SPI RLE-compressed CGA frames, which use a `SPI` signature and custom compression.
- Raw 320x200 16-color EGA screen dumps.

#### Examples

The 1987 release of Crazy Cars has a number of these types screens found within the `FILES/` subdirectory. They're have names such as `GAMEOVER`, `OPEN`, etc. are all exactly 16384 bytes and contain binary data that this tool can export. Apparently, the original game screens were drawn on an Atari ST and exported to the IBM PC.

![Crazy Cars title](testutil/testdata/PRES.png)
![Crazy Cars gameover](testutil/testdata/GAMEOVER.png)
![Crazy Cars modified](testutil/testdata/OPEN-red.png)

#### Limitations

The CGA screens wrapped within DOS command files are all boutique and there are certainly real world examples that may not export correctly without an update to this package.

#### Terminal Utility

A small, standalone program is provided for converting files without the need for writing Go code.

#### [Download the latest release](https://github.com/bengarrett/cga/releases/latest)

```bash
# Or, build the binary
cd cga
go build ./cmd/cga

# Convert a CGA screen to PNG (default 4x scale, cyan palette)
./cga GAME.COM

# Export as a BMP image
./cga GAME.COM output.bmp

# Convert with a custom palette and native 1x scale (320x200)
./cga -palette green -scale 1 TITLE.DAT output.png
```

#### Similar Projects

The excellent [Deark](https://entropymine.com/deark/) supports the dumping of BSAVE and a number of other antique graphic formats.

#### Where to find CGA screens?

- There is a collection of IBM PC, 1980s embedded static screens on [Defacto2](https://defacto2.net/files/intro), ordered by year.
- Games offered on various abandonware sites may contain screens that can be exported using this tool. Generally you want to look for graphical games with exclusive CGA (and possibly Tandy) support for MS-DOS that were released in the mid to late 1980s.

#### Use on GOG?

Some early game titles sold on [GOG](https://www.gog.com/) should also work, however they require installation on a modern system before you can access the original game files.

### License

This project is licensed under the [MIT License](LICENSE).

Test images and binaries located in `testutil/testdata/` remain the copyright of their respective authors and are included strictly for automated regression testing and format conformance.
