<!-- ABOUTME: Design of psc fmt, a formatter for Perl with one style, taken from perlstyle, and one setting. -->
<!-- ABOUTME: Covers the command, the style with examples, long lines, what is never touched, how it stays safe, and the order of work. -->

# Design: `psc fmt`

**Status:** accepted, 2026-12-28, by perigrin directly. Issue e7b7628a. Five rules of §4 and §5 changed on 2026-12-29 by perigrin's decision ("Change all five"), after he read files formatted at 78; each is marked *perigrin, 2026-12-29*.

## 1. Why

perigrin, 2026-12-28, on a perltidy mode for psc: "Something akin to ruff or gofumpt/gofmt where it has defaults that match perlstyle.pod with minimal config choices".

perltidy has hundreds of options, so each project has its own style and a file that describes it. `psc fmt` has one style. Nobody has to choose it, and nobody has to discuss it.

**Goals**

- One style: the layout rules of perlstyle.
- One setting: the length of a line.
- It never changes what a program does.
- Perl need not be installed.

**Not goals:** to give what perltidy gives; to change words, brackets, commas or semicolons; to judge code (that is `psc lint`, 7188eee0).

## 2. Approaches

| | What it would be | For and against |
|---|---|---|
| **Set the blanks between tokens, on psc's own parse tree** (chosen) | Keep each token as it is; decide only the blanks and line ends between them. | It can be checked: the result must parse to the same tree. The author's line breaks stay. Two people may still break one call in two ways. |
| Print the tree afresh | Forget the author's layout and lay out everything, as ruff and Prettier do. | One program has one form. But the first run rewrites nearly every file, and a table laid out by hand is lost. |
| Run perltidy with fixed options | `pvx perltidy` with a file of ours. | Little work. But it needs a perl, and it is a guess at Perl's syntax where psc has a parser. |

perigrin on line breaks, asked whether to keep them as gofmt does: "Also line length I think is our first config because I agree with you but I want to wrap at 78 chars because I do a lot of work on several different monitors".

## 3. The command

```
psc fmt lib script/run.pl     # formats the files where they are, and names those it changed
psc fmt --check lib           # changes nothing, shows the differences, fails if there are any
psc fmt -                     # reads a program and prints it formatted, for editors
```

A directory means the Perl files under it, chosen as `psc check` chooses them, but not those in `blib` or in a directory whose name starts with a dot, unless that is the one named. A file that needs no change is not written. A file that is written keeps its permissions, and its owner and group where the system allows it, and is replaced in one step, so that a crash cannot leave half of it. Other hard links to it keep the old text. A file that was edited while psc was formatting it, or that is read-only, stays as it is.

The setting is `line_length`, under `[psc.fmt]` in pvm's configuration, for a project or for a person:

```toml
[psc.fmt]
line_length = 78
```

**Not set, no line is broken.** The project's value goes before the person's.

A person can have a setting that the project does not have, without a fight over it. A formatter that also joins lines would undo at one desk what it did at the other. `psc fmt` never joins lines, but for closing brackets and braces (§4), so what is broken at 78 also passes where 100 is set, or nothing.

## 4. The style

Each rule is perlstyle's unless it says *ours*, where perlstyle is silent or leaves it open.

### Blocks

```perl
# before                          # after
if($x>1){                         if ($x > 1) {
  go( $x );                           go($x);
} else {                          }
  stop () ;                       else {
}                                     stop();
                                  }
```

- Four columns to a level, with spaces and no tabs.
- The `{` stands on the line of its keyword. Where the condition takes several lines, the `{` stands on a line of its own, below the keyword, unless the last of them has only closing brackets (§5).
- `else`, `elsif` and `continue`, and also `catch` and `finally` (*ours*), start a line. In perl's own library it is nearly even: 2,593 times `} else`, 2,097 times on a line of its own. The `while` of a `do { … } while` stays beside its `}`.
- A block written on one line stays on one line, while it is not too long.
- Where brackets that open on one line close on lines of their own, their closers stand on one, `});`, if only blanks are between them (*the coordinator, 2026-12-29*).
- A label stands one level further out than its loop's body.

### Inside a line

- A space on both sides of an operator, but not of `->`, `++`, `--`, `**`, nor after `!`, `\`, `~` and a sign (*ours*: perlstyle says "most operators").
- `..` and `...` have a space on both sides, unless each side is a single token and no pattern: `1..10` and `0..$#list`, but `0 .. $n - 1` and `/a/ .. /b/`. *Found while building:* without spaces, `/a/../b/` reads as a path.
- A space after a comma, none before a comma or a `;`.
- No space between a function's name and its `(`; one after a keyword: `print($x)`, but `if ($x)`, `my ($x)`, `return ($x)`. *Found while building:* after `print`, `sort` and the like, and after a word that follows another word, the blank or its absence stays as written. `sort(f(@x))` sorts what `f` gives, and `sort(f (@x))` sorts by `f`. The block in `print {$fh}` and the bracket in `-e ($file)` stay as written too.
- No space inside `( )` and `[ ]`; one inside the `{ }` of a hash or a short block (*ours*).
- No space in a simple subscript, one on each side in a complex one: `$a[$i]`, `$h{name}`, but `$a[ $i + 1 ]`, `$h{ lc $name }`. Simple is a single word, number, string or variable.
- One space between a sub's name and its signature (*ours*).

### Things that line up

```perl
# before                          # after
my %colour = (                    my %colour = (
    red => 1,                         red   => 1,
    green => 22,  # not blue          green => 22,    # not blue
    teal => 3, # nearly               teal  => 3,     # nearly
);                                );

my $id = shift;                   my $id   = shift;
my $name = shift;                 my $name = shift;
```

`=>`, the `=` of assignments, and comments at the end of a line line up over lines that follow each other. A blank line, a line of comment, or an item that takes several lines ends the group. A pair in a list whose value is broken for its length does not (*the coordinator, 2026-12-29*): its `=>` lines up, and those below it with it. *A builder's choice:* that is any pair with no line end inside brackets, so where the value starts on a line of its own, or is broken at operators. One whose brackets are open, as `headers => {`, still ends the group, since nothing tells there whether the author or psc opened them.

**Which `=` line up** (*perigrin, 2026-12-29*): only those of neighbours of the same kind. Two are of the same kind if they

- have the same operator: `=` or `.=`;
- start with the same word, or both with none: `my`, `our`, `local`, `state`;
- are both a whole variable, or both an element of one: `$x`, or `$h{x}` and `$x->[0]`.

A list in brackets, as in `my ($x, $y) = @_`, does not take part at all.

```perl
my ($self, $name) = @_;
my $id    = $self->id;
my $count = 0;
$total = $count;
$self->{id}   = $id;
$self->{name} = $name;
```

**One-line subs** on lines that follow each other line up their `{` (*perigrin, 2026-12-29*):

```perl
sub first  { $_[0]{first} }
sub second { $_[0]{second} }
```

The price: a longer name in the group changes the lines around it, so a diff shows more lines than were edited. perlstyle asks for it, and gofmt does it too for fields and comments.

*Found while building* (each a builder's choice, not perigrin's):

- **What lines up:** the first `=>` or `=` of a line that holds one whole statement, or one whole item of a list. A line without one, with one of another kind or with several items ends the group, too. For comments, a line without one does not.
- **Comments** stand four blanks after the longest line of the group, as in the example, and one that stands alone four after its line. Lines below one another inside one long item have their comments lined up among themselves. A comment that goes on below the one at the end of a line, in its column, moves with it and does not end the group.
- **A table laid out by hand stays.** Inside a list over several lines, the author's blanks after a comma stay, and those before a `=>` that does not line up. They are kept as they are and not lined up anew, since numbers are often lined up at their right. So a cell that itself becomes longer or shorter moves those after it. In a list on one line they become one.
- **Items below a first one after several blanks** (`(   red => 1,`) keep that column.
- **A choice over several lines is a table** where several blanks stand before a `?`, or after a `?` or a `:`, as in Test2::API's `context_do`. It moves as a whole: each line stays where it stood below the first, and the blanks around `?`, `:` and `=` stay. Its lines are not broken, but in a block.

### Blank lines and comments

- At most one blank line in a row (*ours*). None is added: where a thought ends is the author's to say.
- No blanks at the end of a line, and one line end at the end of the file.
- A comment on a line of its own is indented as the code below it. Its text is not touched. The `#!` line and `# line 12 "file"` stay where they are, and so do blank lines above a `#!`: perl reads it on the first line alone. *Found while building:* a comment before a closing brace is indented as the code above it, inside the block, not as the brace.

### Not followed

Three of perlstyle's points are about more than blanks: the `;` left out in a short block, redundant punctuation, and blank lines between chunks. "Space after last parenthesis matching on current line" is not followed either.

## 5. Long lines

Only with `line_length` set. A line that is longer is broken at the first of these that there is (*perigrin, 2026-12-29*, who had brackets go first until he saw what that gives):

1. **At the brackets that are the statement's main part:** those of the call or the list that it ends with. What is inside goes on lines of its own, one level in, and the closing bracket on another. Pairs with `=>` each get a line. Other items fill the lines.
2. **At the operator with the weakest hold:** *after* it, but *before* `and`, `or`, and a closing `if`, `unless`, `while`, `until`, `for` or `foreach`, and also *before* `?`, `:` and `->` (*ours*: perlstyle's words would leave them at the end of the line, where they are easily missed). What follows is one level in.
3. **At other brackets,** the outermost first, where that is not enough.

**Brackets are the main part** if they end the line, but for a `;` or a `,`, and no operator stands outside them but an assignment, a `=>` or a `->`. After an assignment they must hold more than one word, variable or string: `my $x = caller($level)` breaks after `=`. So `foo($x, $y)`, `my %h = (...)` and `my $x = Foo->new(...)` open. `$end ? caller(0) : caller($level)`, `go($x) while ($y)` and `$x == 5 || die(...)` do not, since they have an operator that comes first. After a comma outside the brackets, as in `push @list, { ... }`, only a hash or an array is the main part.

**A condition stays closed** (*perigrin, 2026-12-29*): the brackets after `if`, `elsif`, `unless`, `while` and `until` are never opened. The line is broken inside them, by the same rules, one level in. So are brackets in a condition that stand around an operator, as in `$x && ($y || $z)`. After a condition over several lines the `{` stands on a line of its own, if the last of them has text of the condition. Where that has only closing brackets, as after a condition that is one call, the `{` follows them (*the coordinator, 2026-12-29*). That is for brackets that open on the line of the `if` (*a builder's choice*); others close further in, where a `{` would be lost:

```perl
if (length $user &&
    !defined $request->{headers}{'proxy-authorization'})
{

if (_match_codeblock(
    $textref, qr/\G\s*/, $ldel_inner, qr/\G\s*($rdel_inner)/, $ldel_inner
)) {
```

**Brackets around a text that will not fit anyway stay closed** (*perigrin, 2026-12-29*; that it is for these alone is the coordinator's reading). That is where all they hold is one string, or another single token, that is too long for a line of its own, also with a `. "\n"` after it, or a call that holds just that. Any other break is made if it takes something off the line, also where a line stays too long:

```perl
carp "Request to remove file $fname could not be completed since it is not there!\n"
    if $^W;
```

**A match stays with its pattern** (*the coordinator, 2026-12-29*): `=~` and `!~` are no place to break. Nor is a `->` before them, and brackets before them that stand around an operator, or are a condition's, stay whole.

**A variable or a class stays with its first `->`** (*the coordinator, 2026-12-29*): `$xml->findvalue(...)` and `Foo->new(...)` stay together. A chain is broken from its second call on.

**After a closing `if`** or the like on a line of its own, what follows is one level further in than the `if` (*the coordinator, 2026-12-29*).

**A chain of `map`, `grep` and `sort` gets a line for each** (*perigrin, 2026-12-29*), and one for the list at its end, all as deep as the first. That is where the chain does not fit in the line after the `=`, `return`, `(` or `,`. None of the blocks is opened for that; one that is too long for its own line is, by the other rules.

```perl
my @r =
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    @input_list_of_words;
```

What becomes of the other forms (*a builder's choice*, but for the last, which is the coordinator's):

- `map lc, grep /x/, @y`: the same, with each comma at the end of its line.
- `sort by_name @x` and `sort $by @x`: the name stands beside `sort`, and the list on the next line.
- `sort @x`, `keys %h`: one line.
- `reverse sort { ... }`, `uniq map { ... }`, `sort map { ... }`: a word that has nothing of its own but what follows stays beside it.
- `map({ ... } @x)`: a call, broken at its brackets.
- A chain that starts a statement: what follows the first is one level in, as after any statement's first line.
- A single `map { ... } @list`: before the list, if both lines then fit, and otherwise in the block.

What was broken is looked at again, until each line is short enough or nothing is left to break.

```perl
my $report = build_report($customer, $start_date, $end_date, include_refunds => 1, currency => 'USD');

open(my $handle, '<', $configuration_file) or die "Can't read the configuration: $!";
```

At 78:

```perl
my $report = build_report(
    $customer, $start_date, $end_date,
    include_refunds => 1,
    currency        => 'USD'
);

open(my $handle, '<', $configuration_file)
    or die "Can't read the configuration: $!";
```

The first ends with a call. In the second, `or` has the weakest hold.

There is no comma after `'USD'`, because the author wrote none.

*Found while building* (each a builder's choice, not perigrin's):

- **Breaking goes first, lining up last.** Lines are measured with one blank before what may line up. A line that lining up would make too long does not take part, and ends the group. Comments first come nearer, to one blank instead of four. So the second run sees the lines the first one saw, and gives the same.
- **A call before the operator.** In `go($x, $y) if $z;` the line may get too long before the `if`. Then a break before `if` is not enough, so the brackets of `go` open first, and `) if $z;` may stay on one line.
- **"The weakest hold" counts `?`, `:` and `->`, too.** A choice is broken before the operators inside it, and an assignment or an `or` around it before the choice. For what follows a comma outside brackets, the comma counts as an operator, too. A line is broken at as many of the weakest operators as it needs, but at each `?` and `:` of a choice.
- **Several statements** on a line each get a line, first of all. So do those of a block that is broken. In a list that already takes several lines, a long line is broken between its items before the brackets inside them.
- **A line that is too long by its comment alone is not broken.** The code before the comment would be taken apart for nothing.
- **Not broken either:** after an operator that stands first on its line, at brackets that hold a simple subscript, in an attribute, at those of a `print (` or `sort (` written with a blank, since `perl -w` warns where its line does not close them, and where a break could mean something, as between a word psc does not know and what follows it, or before a here-document's text has come. Other subscripts and `@{ ... }` come last of all.

A string, a pattern, a comment and a `qw` list are never broken, so some lines stay long. In perl's library one line in fifty is over 78; of those, a fifth are comments, and one in forty has a `qw`. A line's length is counted in characters, not bytes.

## 6. What is never touched

- The inside of a string, a pattern, a `qw`, a here-document, a `format` and POD, and what follows `__END__` or `__DATA__`.
- What stands between `#<<<` and `#>>>`, each on a line of its own. perltidy uses the same marks, so existing code already has them.
- The file's kind of line end, and a byte order mark.
- A file that psc cannot read: a syntax error, or a source filter, in the file or in a module it uses. It is named, and the command fails after it has done the others.
- What the parser reads in more than one way. It moves as a whole to its indentation, and its inside stays, but for the tabs before a line, which become spaces. *Found while building:* about 3 statements in 100 of perl's library have such a piece, but the piece itself is small, often one name. So only the smallest node with several readings stays. What stands around it is formatted, and so is a block inside it that all its readings have. A line that is too long may still end after a comma of it, or after a block with a blank behind it (*added 2026-12-29*): `grep f1($_, 2), map ...` has two readings where `f1` is a sub of the file, and both go on with another item there.
- Whether there is a blank between a word psc does not know, as from a module that is not installed, and what follows it. `foo -1` and `foo - 1` can be two programs. So too after the class in `print x Foo .2`, where the method stands before its class.
- A file in which such a word stands before what may open a here-document, a pattern or a glob: `foo <<A`, `foo / 2; $x / 3`. If psc took it for an operator and perl does not, all that follows is read wrongly, before and after formatting alike, so the check cannot see it. The message names the line, the word, the module and what to write instead; `-I` and `PERL5LIB` say where the module is. A word with its package (`Other::f <<A`) is refused unless psc knows that sub, since any code may define it. *Found while building:* that is 7 of 10,838 files of the corpora.
- A file with a line end between a sigil and a `$x` that has a subscript, as in `f(@⏎$x{a})`. psc reads `@$` and a word `x` there, before and after formatting alike. So the check of §7 looks at the text too: a `$` at the end of a variable and a name must touch in both texts, or in neither.

## 7. How it stays safe

**Each result is checked before it is written.** It is parsed again, and must have the same tokens, comments and POD, and the same readings. If not, the file stays as it was, and psc says that this is a fault of psc's.

This works because a token holds its text exactly, and what lies between two tokens is only blanks, comments, POD and the bodies of here-documents. Tried on 252 files of perl 5.42.0's library, that was so but for one thing: the class in `my Dog $spot` lies outside the tokens, too. So text of any other kind between two tokens is kept as it is.

**One thing does change: line numbers.** Where a line is broken or a blank line goes, the code below has other numbers in the messages of `die` and `warn`, and in `__LINE__`. Every formatter does that. A program that depends on its own line numbers, as some tests do, needs the marks of §6.

**Tests:**

- Pairs of before and after for each rule, in Markdown. They are the full description of the style.
- Each file of the corpus: the check holds, and formatting twice gives what formatting once gives.
- The same files with their blanks changed at random where that means nothing.
- Where perl 5.42.0 is there: `B::Deparse` gives the same before and after, for files of the corpus, for small programs chosen for their blanks, and for random ones. This is the one test that does not lean on psc's own parser. psc itself never runs a perl to format.

## 8. The order

1. **The command, the blanks, the indentation, and the check of §7.** Useful by itself.
2. **Lining up, and long lines** with the setting.
3. **The editor:** formatting a file on request or when it is saved. A file with a syntax error is left alone.

**In the editor** (*added 2026-12-29*), `psc lsp` answers `textDocument/formatting`. An editor that formats when it saves asks for the same, so the server does nothing at a save by itself. The answer is one edit for each run of blanks that changes, so that the cursor and the folds stay. The editor's own tab size is not read: the style is the one of §4. `line_length` is taken from the project nearest to the file, and then from the person, since the directory an editor starts the server in says little. A file that stays as it is gets no edits, and the reason goes to the server's log: an error would be shown at each save. One file is formatted at a time, beside the other requests. That stops when the request is cancelled, or when the text is changed or closed. A file with a `\r` that no `\n` follows is left alone for now: it is a line end to an editor and none to psc, so the edits would be in the wrong place.

It needs nothing from the new flow analysis, so both can be built at the same time.

## 9. Not now

- **`.perltidyrc`.** perigrin, 2026-12-28: "I'd love to eventually read and support perltidyrc files as well … but that's like a much later thing". The first step would be to read what already has a counterpart here (`-l=78` is `line_length`), and to name the options that are passed over. Each further one makes a rule of §4 a setting, and that is decided one at a time.
- Breaking `qw` lists and comments.
- Formatting only a part of a file.
