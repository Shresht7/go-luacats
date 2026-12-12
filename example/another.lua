---@meta

--- MultiReturn returns two integers.
---@return integer
---@return integer
function MultiReturn() end

--- Sum returns the total of all values.
---@param ... integer
---@return integer
function Sum(...) end

--- Map applies fn to each value.
---@param values integer[]
---@param fn fun(arg1: integer): integer
---@return integer[]
function Map(values, fn) end

--- ID is a user identifier.
---@alias ID integer

--- Greeter creates a greeting.
---@alias Greeter fun(name: string): string

--- Reader reads values by name.
---@class Reader
local Reader = {}

---@param name string
---@return integer
---@return any
function Reader:Read(name) end

--- Base provides shared fields.
---@class Base
---@field ID integer
local Base = {}

--- User has embedded Base fields promoted to User.
---@class User
---@field ID integer
---@field Name string
local User = {}

--- Rename updates the user's name.
---@param name string
function User:Rename(name) end

--- ServerState represents a connection state.
---@alias ServerState integer

---@type ServerState
StateIdle = 0

---@type ServerState
StateConnected = 1

---@type ServerState
StateError = 2

