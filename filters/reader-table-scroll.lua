-- The built-in HTML reader needs a focusable local scrollport, not a change
-- to Pandoc's native table layout or caption. Label captioned scrollports
-- from the document itself; uncaptioned tables need no invented UI text.
function Table(tbl)
  if FORMAT ~= "html" then
    return nil
  end

  local attributes = { tabindex = "0" }
  local caption = pandoc.utils.stringify(tbl.caption.long)
  if caption ~= "" then
    attributes.role = "region"
    attributes["aria-label"] = caption
  end
  return pandoc.Div({ tbl }, pandoc.Attr("", { "reader-table-scroll" }, attributes))
end
