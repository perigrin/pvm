# ABOUTME: A module that has exit come back in every package.
# ABOUTME: TestWhatIsFound uses it.
package NoExit;
use v5.36;

BEGIN {
    *CORE::GLOBAL::exit = sub { 1 };
}

1;
