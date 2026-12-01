module Data.AppConfig exposing (AppConfig, decoder, default)

import Json.Decode as D
import Json.Decode.Pipeline as P


type alias AppConfig =
    { basePath : String
    , monitorVisible : Bool
    , deleteVisible : Bool
    }


decoder : D.Decoder AppConfig
decoder =
    D.succeed AppConfig
        |> P.optional "base-path" D.string ""
        |> P.required "monitor-visible" D.bool
        |> P.optional "delete-visible" D.bool True


default : AppConfig
default =
    AppConfig "" True True
