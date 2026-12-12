---@meta

--- Represents a location
---@class Loc
---@field X integer
---@field Y integer
local Loc = {}

--- Represents a cursor
---@class Cursor
---@field Loc Loc
local Cursor = {}

--- Moves the cursor up
function Cursor:Up() end

--- Moves the cursor down
function Cursor:Down() end

--- Chunks a slice into smaller slices
---@param s integer[]
---@return integer[][]
function Chunk(s) end

--- Maps locations to keys
---@param m table<string,Loc>
function MapLoc(m) end

--- Returns a function that generates integers
---@return fun(): integer
function IntSeq() end

---@alias ServerState integer

--- TODO: Add support for enums
---@type ServerState
StateIdle = 0

--- TODO: Add support for enums
---@type ServerState
StateConnected = 1

--- TODO: Add support for enums
---@type ServerState
StateError = 2

--- TODO: Add support for enums
---@type ServerState
StateRetrying = 3

---@return string
function ServerState:String() end

