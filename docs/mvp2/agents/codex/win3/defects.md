# Defects

none

Case 5 did not meet the requested expectation, but `attrib +R` on a Windows directory does not revoke write permission; it is not a valid read-only-directory simulation. The successful write therefore is not filed as an application defect. A future acceptance run should use a temporary directory with a reversible deny-write ACL and restore it immediately afterward.

Case 13 remains a coverage gap, not a defect: no genuine Ctrl+C was injected.
