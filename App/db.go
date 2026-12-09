/*
Copyright 2020-2021 by Milo Christiansen

This software is provided 'as-is', without any express or implied warranty. In
no event will the authors be held liable for any damages arising from the use of
this software.

Permission is granted to anyone to use this software for any purpose, including
commercial applications, and to alter it and redistribute it freely, subject to
the following restrictions:

1. The origin of this software must not be misrepresented; you must not claim
that you wrote the original software. If you use this software in a product, an
acknowledgment in the product documentation would be appreciated but is not
required.

2. Altered source versions must be plainly marked as such, and must not be
misrepresented as being the original software.

3. This notice may not be removed or altered from any source distribution.
*/

package main

import _ "modernc.org/sqlite"
import "database/sql"

var DB *sql.DB

const (
	UserProviderGoogle = iota // Currently the only one.
)

/*
Commands for cleaning foreign key screw ups from the DB.

DELETE FROM Articles WHERE Feed NOT IN (SELECT ID FROM Feeds);
DELETE FROM ReadFlags WHERE Article NOT IN (SELECT ID FROM Articles);
DELETE FROM PausedFlags WHERE Feed NOT IN (SELECT ID FROM Feeds);
DELETE FROM Subscribed WHERE Feed NOT IN (SELECT ID FROM Feeds);
*/

var InitCode = `
create table if not exists Users (
	ID text primary key,

	Provider integer,
	Subject text not null
);

create table if not exists Feeds (
	ID text primary key,

	URL text unique not null,

	HTTPError integer default 200 not null
);
create unique index if not exists FeedURLs on Feeds(URL);

create table if not exists Articles (
	ID text primary key,
	Feed text not null,

	Title text collate nocase,
	URL text unique not null,

	Published integer,

	foreign key (Feed) references Feeds(ID) on delete cascade
);
create unique index if not exists ArticleURLs on Articles(URL);

create table if not exists ReadFlags (
	User text not null,
	Article text not null,
	ReadTime integer not null default (strftime('%s', 'now')),

	foreign key (Article) references Articles(ID) on delete cascade
);

create table if not exists PausedFlags (
	User text not null,
	Feed text not null,

	foreign key (Feed) references Feeds(ID) on delete cascade
);

create table if not exists Subscribed (
	User text not null,
	Feed text not null,
	Name text collate nocase,

	foreign key (Feed) references Feeds(ID) on delete cascade
);

create table if not exists PushSubscriptions (
	User text not null,
	Endpoint text not null,
	P256DH text not null,
	Auth text not null,

	foreign key (User) references Users(ID) on delete cascade
);
`

var Queries = map[string]*queryHolder{
	// Auth
	"GetUID": {`
		select ID from Users where Provider = ?1 and Subject = ?2;
	`, nil},
	"CreatNewUser": {`
		insert into Users (ID, Provider, Subject) values (?1, ?2, ?3);
	`, nil},

	// Feeds
	// GET /api/feeds
	"FeedList": {`
		select ID, (
				select Name from Subscribed where Feed = Feeds.ID and User = ?1
			) as Name, URL, (
			ID in (select Feed from PausedFlags where User = ?1)
		), HTTPError from Feeds where (
			ID in (select Feed from Subscribed where User = ?1)
		) order by Name;
	`, nil},
	// GET /api/feeds/:id
	"FeedDetails": {`
		select ID, (
			select Name from Subscribed where Feed = ?2 and User = ?1
		), URL, (
			ID in (select Feed from PausedFlags where User = ?1)
		), HTTPError from Feeds where (
			ID = ?2 and
			ID in (select Feed from Subscribed where User = ?1)
		);
	`, nil},
	// GET /api/feeds/:id/articles
	"FeedArticles": {`
		select ID, Title, URL, Published, (
			ID in (select Article from ReadFlags where User = ?1)
		) from Articles where (
			Feed = ?2 and
			Feed in (select Feed from Subscribed where User = ?1)
		) order by Published;
	`, nil},
	// POST /api/feeds
	"FeedExistsByURL": {`
		select ID from Feeds where URL = ?1 union select "" order by 1 desc limit 1;
	`, nil},
	"FeedAdd": {`
		insert into Feeds (ID, URL) values (?1, ?2);
	`, nil},
	"FeedAlreadySubscibed": {`
		select exists(select 1 from Subscribed where User = ?1 and Feed = ?2);
	`, nil},
	"FeedSubscibe": {`
		insert into Subscribed (User, Feed, Name) values (?1, ?2, ?3);
	`, nil},
	// DELETE /api/feeds/:id
	"FeedUnsub1": {`
		delete from Subscribed where User = ?1 and Feed = ?2;
	`, nil},
	"FeedUnsub2": {`
		delete from PausedFlags where User = ?1 and Feed = ?2;
	`, nil},
	"FeedHasSubs": {`
		select exists(select 1 from Subscribed where Feed = ?1 limit 1);
	`, nil},
	"FeedDelete": {`
		delete from Feeds where ID = ?1;
	`, nil},
	// PATCH /api/feeds/:id (pause)
	"FeedExists": {`
		select exists(select 1 from Feeds where ID = ?1 limit 1);
	`, nil},
	"FeedPause": {`
		insert into PausedFlags (User, Feed) values (?1, ?2);
	`, nil},
	"CleanPausedFlags": {`
		delete from PausedFlags where rowid not in (
			select min(rowid) from PausedFlags group by User, Feed
		);
	`, nil},
	// PATCH /api/feeds/:id (unpause)
	"FeedUnpause": {`
		delete from PausedFlags where User = ?1 and Feed = ?2;
	`, nil},
	// PATCH /api/feeds/:id (rename)
	"FeedRename": {`
		update Subscribed set Name = ?3 where User = ?1 and Feed = ?2;
	`, nil},

	// Articles
	// PATCH /api/articles/:id (mark read)
	"ArticleRead": {`
		insert into ReadFlags (User, Article) values (?1, ?2);
	`, nil},
	"CleanReadFlags": {`
		delete from ReadFlags where rowid not in (
			select min(rowid) from ReadFlags group by User, Article
		);
	`, nil},
	// PATCH /api/articles/:id (mark unread)
	"ArticleUnread": {`
		delete from ReadFlags where User = ?1 and Article = ?2;
	`, nil},
	// GET /api/getunread
	"GetUnread": {`
		select a.ID, a.Title, a.URL, fn.Name, fn.Feed, a.Published from Articles a
		inner join Subscribed fn on fn.Feed = a.Feed and fn.User = ?1 where (
			not a.ID in (select Article from ReadFlags where User = ?1) and
			not a.Feed in (select Feed from PausedFlags where User = ?1)
		) order by Published;
	`, nil},
	// GET /api/recentread
	"GetRecentRead": {`
		select a.ID, a.Title, a.URL, fn.Name, fn.Feed, a.Published, rf.ReadTime from Articles a
		inner join Subscribed fn on fn.Feed = a.Feed and fn.User = ?1
		inner join ReadFlags rf on rf.Article = a.ID and rf.User = ?1
		order by rf.ReadTime desc limit 25;
	`, nil},

	// Push subscriptions
	// POST /api/push/subscription
	"PushSubInsert": {`
		insert into PushSubscriptions (User, Endpoint, P256DH, Auth) values (?1, ?2, ?3, ?4);
	`, nil},
	"PushSubGetByUser": {`
		select Endpoint, P256DH, Auth from PushSubscriptions where User = ?1;
	`, nil},
	// DELETE /api/push/subscription
	"PushSubDelete": {`
		delete from PushSubscriptions where User = ?1 and Endpoint = ?2;
	`, nil},
	"PushSubExists": {`
		select exists(select 1 from PushSubscriptions where User = ?1 and Endpoint = ?2);
	`, nil},

	// Background updater
	"GetAllFeeds": {`
		select URL, ID from Feeds;
	`, nil},
	"ArticleExistsByURL": {`
		select ID from Articles where URL = ?1 union select "" order by 1 desc limit 1;
	`, nil},
	"ArticleAdd": {`
		insert into Articles (ID, Feed, Title, URL, Published) values (?1, ?2, ?3, ?4, ?5);
	`, nil},
	"FeedListSubs": {`
		select User, Name from Subscribed where Feed = ?1;
	`, nil},
	"UpdateFeedErrState": {`
		update Feeds set HTTPError = ?2 where ID = ?1;
	`, nil},
}

// databaseDSN builds the SQLite connection string. modernc.org/sqlite uses
// _pragma for connection-level settings; legacy _foreign_keys and
// _busy_timeout query parameters are silently ignored.
func databaseDSN(path string) string {
	return "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)"
}

// initDB opens the configured SQLite database and prepares the shared
// statements. It is called from main rather than from init so tests and tooling
// do not create or modify a local feeds.db as a side effect.
func initDB() {
	var err error
	DB, err = sql.Open("sqlite", databaseDSN(DatabasePath))
	if err != nil {
		panic(err)
	}

	// SQLite allows one writer. Serialize this small app's database access in
	// the process and let WAL + the busy timeout handle external contention,
	// rather than returning SQLITE_BUSY to web handlers during background work.
	DB.SetMaxOpenConns(1)
	DB.SetMaxIdleConns(1)

	_, err = DB.Exec(InitCode)
	if err != nil {
		panic("Error loading DB init code:\n" + err.Error())
	}

	for _, v := range Queries {
		err := v.Init()
		if err != nil {
			panic("Error loading query: " + v.Code + "\n\n" + err.Error())
		}
	}
}

type queryHolder struct {
	Code   string
	Preped *sql.Stmt
}

func (q *queryHolder) Init() error {
	var err error
	q.Preped, err = DB.Prepare(q.Code)
	return err
}
