# -*- coding: utf-8 -*-
import sqlite3, json
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()
names = ["hentai1.io", "nhentaiyaoi.com", "yurionair.top", "viyafansub.com", "comic-walker.com", "hakusensha-e.net"]
for n in names:
    print("==", n)
    for r in cur.execute("SELECT website_id,name,domain,base_domain,nsfw,check_status,http_status,final_url,title,notes FROM websites WHERE base_domain=? OR domain=? OR url LIKE ?", (n, n, "%"+n+"%")):
        print("   ", json.dumps(dict(r), ensure_ascii=False))
    for r in cur.execute("SELECT website_id,http_status,final_url,title,parked,login_required,captcha,error FROM check_results WHERE website_id IN (SELECT website_id FROM websites WHERE base_domain=? OR domain=?)", (n, n)):
        print("   CR", json.dumps(dict(r), ensure_ascii=False))
