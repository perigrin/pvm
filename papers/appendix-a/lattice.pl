# ABOUTME: The paper's Complete Type Hierarchy as data: each type and its immediate supertypes.
# ABOUTME: Loaded by lattice-check.pl (lattice laws) and paper-oracle.t (perl as oracle); edit only here.
use v5.44;
use utf8;
use warnings FATAL => "all";

# A type may have more than one parent: the hierarchy is a DAG. Unknown is
# the top and None the bottom; None's edges are DERIVED (it is below every
# type), never listed.
return {
    List      => ['Unknown'],
    Void      => ['List'],
    Scalar    => ['List'],
    Array     => ['List'],
    Hash      => ['List'],

    'Tied[Scalar]' => ['List'],
    'Tied[Array]'  => ['List'],
    'Tied[Hash]'   => ['List'],

    Undef     => ['Scalar'],
    Str       => ['Scalar'],
    Num       => ['Str'],
    Int       => ['Num'],
    Inf       => ['Str'],
    NaN       => ['Str'],
    VString   => ['Str'],
    DualVar   => ['Scalar'],
    Boolean   => ['Scalar'],
    True      => [ 'Int', 'Boolean' ],
    False     => [ 'DualVar', 'Boolean' ],
    Glob      => ['Scalar'],

    Ref           => ['Scalar'],
    ScalarRef     => ['Ref'],
    LValueRef     => ['ScalarRef'],
    GlobRef       => ['ScalarRef'],
    ArrayRef      => ['Ref'],
    HashRef       => ['Ref'],
    CodeRef       => ['Ref'],
    'Ref[Regexp]' => ['ScalarRef'],                 # a REGEXP is a scalar, as a glob is
    'Ref[IO]'     => [ 'Ref', 'Blessed[Ref]' ],   # perl blesses every IO reference
    'Ref[Format]' => ['Ref'],

    'Blessed[Ref]'         => ['Ref'],
    'Blessed[Ref[Scalar]]' => [ 'ScalarRef', 'Blessed[Ref]' ],
    'Blessed[LValueRef]'   => [ 'LValueRef', 'Blessed[Ref[Scalar]]' ],
    'Blessed[Ref[Glob]]'   => [ 'GlobRef',   'Blessed[Ref[Scalar]]' ],
    'Blessed[Ref[Array]]'  => [ 'ArrayRef',  'Blessed[Ref]' ],
    'Blessed[Ref[Hash]]'   => [ 'HashRef',   'Blessed[Ref]' ],
    'Blessed[Ref[Code]]'   => [ 'CodeRef',   'Blessed[Ref]' ],
    'Blessed[Ref[Format]]' => [ 'Ref[Format]', 'Blessed[Ref]' ],
    Regex                  => [ 'Ref[Regexp]', 'Blessed[Ref[Scalar]]' ],    # Blessed[Ref[Regexp]]
    Object                 => ['Blessed[Ref]'],

    Code      => ['Unknown'],
    IO        => ['Unknown'],
    Format    => ['Unknown'],
    'Tied[IO]' => ['Unknown'],
};
