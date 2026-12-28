import XCTest
import SwiftTreeSitter
import TreeSitterFIRRTL

final class TreeSitterFIRRTLTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_firrtl())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading FIRRTL grammar")
    }
}
