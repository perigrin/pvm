S=/tmp/claude-0/s/688227450205/scratchpad/fcore; until ! pgrep -f 'prog9.sh f.42' >/dev/null; do sleep 5; done
for l in l.dx l.bad; do BIN=flow6.test bash $S/redo8.sh 42 /opt/perl-5.42.0/bin/perl $l cpan > $S/out/$l.42.t6; grep -a "over [0-9]* files\|bin/perl:$" $S/out/$l.42.t6 | cut -c1-230; done
