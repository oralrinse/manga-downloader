# -*- coding: utf-8 -*-
import sqlite3, json
DB = "file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro"
con = sqlite3.connect(DB, uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()

def q(label, sql):
    print("\n###", label)
    try:
        for r in cur.execute(sql):
            print("  ", tuple(r))
    except Exception as e:
        print("  ERR", e)

for t in ["websites", "source_rules", "website_sources", "repositories", "domains", "check_results"]:
    n = cur.execute("SELECT COUNT(*) FROM %s" % t).fetchone()[0]
    print("%-16s %d" % (t, n))

q("nsfw values", "SELECT nsfw, COUNT(*) FROM websites GROUP BY nsfw")
q("distinct base_domain", "SELECT COUNT(DISTINCT base_domain) FROM websites")
q("distinct domain", "SELECT COUNT(DISTINCT domain) FROM websites")
q("distinct canonical lower trim", "SELECT COUNT(DISTINCT lower(trim(base_domain))) FROM websites")
q("null/blank base_domain", "SELECT COUNT(*) FROM websites WHERE base_domain IS NULL OR trim(base_domain)=''")
q("language top", "SELECT language, COUNT(*) c FROM websites GROUP BY language ORDER BY c DESC LIMIT 25")
q("category", "SELECT category, COUNT(*) c FROM websites GROUP BY category ORDER BY c DESC LIMIT 30")
q("region", "SELECT region, COUNT(*) c FROM websites GROUP BY region ORDER BY c DESC LIMIT 15")
q("license_status", "SELECT license_status, COUNT(*) c FROM websites GROUP BY license_status ORDER BY c DESC")
q("primary_ecosystem", "SELECT primary_ecosystem, COUNT(*) c FROM websites GROUP BY primary_ecosystem ORDER BY c DESC LIMIT 20")
q("check_status", "SELECT check_status, COUNT(*) c FROM websites GROUP BY check_status ORDER BY c DESC")
q("http_status", "SELECT http_status, COUNT(*) c FROM websites GROUP BY http_status ORDER BY c DESC LIMIT 25")
q("check_results method", "SELECT method, COUNT(*) FROM check_results GROUP BY method")
q("cr flags", "SELECT SUM(parked),SUM(login_required),SUM(captcha),SUM(CASE WHEN error IS NOT NULL AND trim(error)<>'' THEN 1 ELSE 0 END),SUM(dns_ok),SUM(https_ok) FROM check_results")
q("cr http buckets", "SELECT http_status, COUNT(*) FROM check_results GROUP BY http_status ORDER BY 2 DESC LIMIT 25")
q("source_rules ecosystem", "SELECT ecosystem, COUNT(*) FROM source_rules GROUP BY ecosystem ORDER BY 2 DESC")
q("source_rules sum rule_count", "SELECT SUM(rule_count), SUM(CASE WHEN rule_count>0 THEN 1 ELSE 0 END) FROM source_rules")
q("website_sources ecosystems", "SELECT ecosystem, COUNT(*) FROM website_sources GROUP BY ecosystem ORDER BY 2 DESC")
q("sites with >=1 rule", "SELECT COUNT(DISTINCT website_id) FROM website_sources")
q("sites with >=1 source_rule via applies_to?", "SELECT COUNT(*) FROM websites WHERE files IS NOT NULL AND trim(files) NOT IN ('','[]')")
q("repos totals", "SELECT COUNT(*), SUM(archived), SUM(disabled), SUM(is_fork), SUM(local_ok) FROM repositories")
q("domains nsfw", "SELECT nsfw, COUNT(*) FROM domains GROUP BY nsfw")
q("domains null tld", "SELECT COUNT(*) FROM domains WHERE tld IS NULL OR tld=''")
q("websites url dup", "SELECT COUNT(*)-COUNT(DISTINCT url) FROM websites")
q("notes non-empty", "SELECT COUNT(*) FROM websites WHERE notes IS NOT NULL AND trim(notes) NOT IN ('','[]')")
print("\n### sample notes")
for r in cur.execute("SELECT website_id, base_domain, notes FROM websites WHERE notes LIKE '%nsfw%' LIMIT 10"):
    print("  ", tuple(r))
for r in cur.execute("SELECT website_id, base_domain, nsfw, notes FROM websites WHERE base_domain LIKE '%hentai%' LIMIT 10"):
    print("  ", tuple(r))
