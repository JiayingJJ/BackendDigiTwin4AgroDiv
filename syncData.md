```mermaid
    flowchart LR
    subgraph SQLite und PostgreSQL
    web([Abruf der Anwendung])
    checkInternetWeb{Prüfung der Internetverbinding}
    backendFetch[Abruf der Daten vom Backend]
    checkLogin([Benutzer angemeldet])
    actionEnd([Eine Aktion vom Benutzer abgeschlossen])

    subgraph Benutzer Aktionen
    action[Datenänderungen durch Benutzer PUSH/PUT/GET/DELETE]
    opfsAction["Speicherung in OPFS mit data_status = "pending""]
    backendAction["API Request in Backend"]
    checkAction{Prüfung der Internetverbinding}
    end

    subgraph Prüfen OPFS
    checkOPFS{in OPFS existiert <span style='color:red'>useremail.sqlite3</span>}
    OPFS[Abruf der Daten in OPFS]
    noOPFS([Anmeldung mit Internet, um <span style='color:red'>useremail.sqlite3</span> lokal zu erstellen])
    checkOPFS--Ja-->OPFS
    checkOPFS--Nein-->noOPFS
    end

    subgraph Prüfen Synchronisierung
    sleep[3 Sek. warten]
    sync[Synchronisierung mit Backend]
    checkSync{Prüfung der Internetverbinding}
    end

    web ---> checkInternetWeb
    checkInternetWeb --Online--> backendFetch
    checkInternetWeb --Offline--> checkOPFS
    checkSync--Offline-->sleep
    checkSync--Online-->sync
    sleep--->checkSync
    OPFS ---> checkLogin
    backendFetch ---> checkLogin
    checkAction --Offline--> opfsAction
    checkAction --Online--> backendAction
    backendAction --->actionEnd
    opfsAction --->actionEnd
    sync --->actionEnd
    actionEnd--->checkLogin
    checkLogin ---> action
    checkLogin ---> checkSync
    action ---> checkAction
    end

```
