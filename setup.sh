#!/bin/bash

FILE='/data/configured.txt'
if [ -f $FILE ]; then
    cat $FILE
else
    /app/proxybot init -f /data/ $EMAIL $PASSWORD
    echo "\n\n---===---"
    /app/proxybot link -f /data/ | grep https >> $FILE
    echo "---===---\n\n"
    cat $FILE
fi

/app/proxybot serve -f /data/
