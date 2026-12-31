#!/bin/bash
# build.sh TAG PERL DIST...: in the box: builds each of /tmp/cpan/DIST in a copy and installs it to /tmp/lib$TAG; "DIST<TAB>ok|step that failed"
T=$1; P=$2; shift 2; L=/tmp/lib$T; B=/tmp/build$T; mkdir -p $L $B
export PERL_USE_UNSAFE_INC=1 PERL5LIB=$L/lib/perl5 PERL_MM_USE_DEFAULT=1 PERL_MM_OPT="INSTALL_BASE=$L INSTALLMAN1DIR=none INSTALLMAN3DIR=none" PERL_MB_OPT="--install_base $L" NONINTERACTIVE_TESTING=1 PATH=$(dirname $P):$PATH
for d; do
  [ -e $B/$d.ok ] && { echo "$d	ok	(before)"; continue; }
  cp -a --no-preserve=ownership -T /tmp/cpan/$d $B/$d || { echo "$d	copy"; continue; }
  cd $B/$d; r=ok
  if [ -e Build.PL ] && { [ ! -e Makefile.PL ] || ! $P -e 1; }; then
    timeout 300 $P Build.PL </dev/null >$B/$d.log 2>&1 && timeout 600 $P ./Build </dev/null >>$B/$d.log 2>&1 && timeout 300 $P ./Build install </dev/null >>$B/$d.log 2>&1 || r=build
  elif [ -e Makefile.PL ]; then
    timeout 300 $P Makefile.PL </dev/null >$B/$d.log 2>&1 && timeout 600 make </dev/null >>$B/$d.log 2>&1 && timeout 300 make pure_install </dev/null >>$B/$d.log 2>&1 || r=build
  else r="no Makefile.PL"; fi
  cd /tmp; [ "$r" = ok ] && touch $B/$d.ok
  echo "$d	$r	$(grep -c '^cc\|^gcc' $B/$d.log) C files	$([ "$r" = ok ] || tail -n 2 $B/$d.log | tr '\n' ' ' | cut -c1-200)"
done
