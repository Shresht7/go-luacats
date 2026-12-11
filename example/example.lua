---@meta

--- The ratio of the circumference to the diameter
---@type number
Pi = 3.14

--- Sum of two integers
---@param a integer
---@param b integer
---@return integer
function Sum(a, b) end

--- Position in 3D space
---@class Position
---@field X number
---@field Y number
---@field Z number
local Position = {}

--- Distance between two positions
---@param a Position
---@param b Position
---@return number
function Distance(a, b) end

--- Line in 3D space
---@class Line
local Line = {}

--- Length of the line
---@return number
function Line:Length() end

--- Transposes a matrix
---@param m integer[][]
---@return integer[][]
function Transpose(m) end

--- Returns two integers
---@return integer
---@return integer
function MultiReturn() end

--- TODO: Does not currently generate correct docs for variadic arguments
--- Sums all numbers in the variadic argument list
---@param nums any
---@return integer
function Variadic(nums) end

