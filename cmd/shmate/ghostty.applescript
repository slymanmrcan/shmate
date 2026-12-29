on run argv
    -- Ghostty 1.4 keeps scripted commands open even with wait disabled.
    -- Only close the exact panel still running this helper's process group.
    if item 1 of argv is "close" then
        set panelTTY to item 2 of argv
        set panelGroup to item 3 of argv as integer
        tell application "Ghostty"
            set panelPane to first terminal whose tty is panelTTY
            if panelGroup > 0 and pid of panelPane is panelGroup then close panelPane
        end tell
        return
    end if

    -- The login can finish after the user has switched tabs. Match the SSH
    -- tty and keep its stable terminal reference across both splits.
    set {loginTTY, helperPath, socketPath} to argv
    tell application "Ghostty"
        set loginPane to first terminal whose tty is loginTTY
        set cfg to new surface configuration
        set environment variables of cfg to {"SHMATE_CONTROL_PATH=" & socketPath}
        set wait after command of cfg to false
    end tell

    -- resize_split takes pixels. Approximate a 30% sidebar and 25% drawer
    -- with 10x20 cells. Keep the default split if sizing fails.
    set dx to 0
    set dy to 0
    try
        set dims to words of (do shell script "/bin/stty -f " & quoted form of loginTTY & " size")
        set dx to (item 2 of dims as integer) * 2
        set dy to (item 1 of dims as integer) * 5
    end try

    tell application "Ghostty"
        set command of cfg to quoted form of helperPath & " panel right"
        set sidePane to split loginPane direction right with configuration cfg
        set sideID to id of sidePane
        try
            if dx > 0 then perform action ("resize_split:right," & dx) on loginPane
        end try
        set command of cfg to quoted form of helperPath & " panel bottom"
        set drawerPane to split loginPane direction down with configuration cfg
        set drawerID to id of drawerPane
        try
            if dy > 0 then perform action ("resize_split:down," & dy) on loginPane
        end try

        -- SwiftUI moves focus to a new pane asynchronously.
        delay 0.2
        if frontmost then
            set activeID to id of focused terminal of selected tab of front window
            if activeID is in {sideID, drawerID} then focus loginPane
        end if
    end tell
end run
